import { useRef, useState } from "react";
import { sendPayment, resolveUPIID } from "../services/api";

function SendMoney({ onBack, accessToken, initialReceiverUPIID = "" }) {
  const [receiverUPIID, setReceiverUPIID] = useState(initialReceiverUPIID);
  const [amount, setAmount] = useState("");
  const [description, setDescription] = useState("");

  const [step, setStep] = useState("form");
  const [loading, setLoading] = useState(false);
  const [verifyingRecipient, setVerifyingRecipient] = useState(false);
  const [recipientVerified, setRecipientVerified] = useState(false);

  const [error, setError] = useState("");
  const [paymentResult, setPaymentResult] = useState(null);

  // Idempotency protection
  const idempotencyKeyRef = useRef(null);
  const paymentFingerprintRef = useRef(null);

  // Generate a local reference only if the backend provides no transaction ID.
  const generateID = () => {
    return `JP-${Date.now()}-${Math.floor(100000 + Math.random() * 900000)}`;
  };

  // Format paise into Indian rupees.
  const formatAmount = (paise) => {
    const rupees = Number(paise) / 100;

    if (!Number.isFinite(rupees)) {
      return "₹0.00";
    }

    return `₹${rupees.toLocaleString("en-IN", {
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    })}`;
  };

  // Verify recipient UPI ID before reviewing payment.
  const handleReview = async () => {
    setError("");
    setRecipientVerified(false);

    const cleanUPI = receiverUPIID.trim();
    const numericAmount = Number(amount);
    const amountPaise = Math.round(numericAmount * 100);

    if (!cleanUPI || !cleanUPI.includes("@")) {
      setError("Please enter a valid receiver UPI ID.");
      return;
    }

    if (!amount || !Number.isFinite(numericAmount) || numericAmount <= 0) {
      setError("Please enter a valid payment amount.");
      return;
    }

    if (!Number.isSafeInteger(amountPaise) || amountPaise <= 0) {
      setError("Please enter a valid amount with paise precision.");
      return;
    }

    if (numericAmount > 100000) {
      setError("Maximum payment amount is ₹1,00,000.");
      return;
    }

    if (!accessToken) {
      setError("Your login session is missing. Please log in again.");
      return;
    }

    setVerifyingRecipient(true);

    try {
      const result = await resolveUPIID(accessToken, cleanUPI);

      if (
        !result.upi_id ||
        result.upi_id.toLowerCase() !== cleanUPI.toLowerCase()
      ) {
        throw new Error("Recipient UPI ID could not be verified.");
      }

      setReceiverUPIID(cleanUPI);
      setRecipientVerified(true);
      setStep("review");
    } catch (err) {
      setError(err.message || "Unable to verify recipient UPI ID.");
    } finally {
      setVerifyingRecipient(false);
    }
  };

  // Process payment through the Go backend.
  const handlePayment = async () => {
    if (loading) return;

    setLoading(true);
    setError("");

    const amountPaise = Math.round(Number(amount) * 100);

    const fingerprint = [
      receiverUPIID.trim().toLowerCase(),
      amountPaise,
      description.trim(),
    ].join("|");

    // Reuse the key when retrying the same payment.
    if (
      !idempotencyKeyRef.current ||
      paymentFingerprintRef.current !== fingerprint
    ) {
      idempotencyKeyRef.current =
        typeof crypto !== "undefined" && crypto.randomUUID
          ? crypto.randomUUID()
          : `${Date.now()}-${Math.random()}`;

      paymentFingerprintRef.current = fingerprint;
    }

    try {
      const response = await sendPayment(
        accessToken,
        {
          receiverUPIID: receiverUPIID.trim(),
          amountPaise,
          description: description.trim(),
        },
        idempotencyKeyRef.current,
      );

      // Read the actual transaction returned by the backend.
      const transaction = response.transaction || response;

      const backendID =
        transaction.id ||
        transaction.ID ||
        transaction.transaction_id ||
        transaction.transactionId;

      const transactionID = backendID || generateID();

      // Read the actual amount recorded by the backend.
      const returnedAmount =
        transaction.amount_paise ?? transaction.AmountPaise;

      const parsedAmount = Number(returnedAmount);

      const hasBackendAmount =
        returnedAmount !== undefined &&
        returnedAmount !== null &&
        Number.isSafeInteger(parsedAmount) &&
        parsedAmount > 0;

      const actualAmountPaise = hasBackendAmount ? parsedAmount : amountPaise;

      // Determine payment status from the backend.
      const rawStatus = String(
        transaction.status || response.status || "UNKNOWN",
      ).toUpperCase();

      let displayStatus = "NOT CONFIRMED";

      if (
        ["COMPLETED", "SUCCESS", "SUCCESSFUL", "PROCESSED"].includes(rawStatus)
      ) {
        displayStatus = "SUCCESS";
      } else if (["FAILED", "FAILURE", "REJECTED"].includes(rawStatus)) {
        displayStatus = "FAILED";
      } else if (rawStatus === "PENDING") {
        displayStatus = "PROCESSING";
      } else if (rawStatus === "REVERSED") {
        displayStatus = "REVERSED";
      }

      setPaymentResult({
        amountPaise: actualAmountPaise,
        requestedAmountPaise: amountPaise,

        // Detect discrepancies between entered and recorded amounts.
        backendAmountMismatch:
          hasBackendAmount && actualAmountPaise !== amountPaise,

        isBackendAmount: hasBackendAmount,

        receiverUPIID: receiverUPIID.trim(),
        transactionID,
        isBackendTransactionID: Boolean(backendID),
        status: displayStatus,
        message: response.message || "Payment request processed.",
      });

      setStep("result");

      // A completed request gets a new key for the next payment.
      idempotencyKeyRef.current = null;
      paymentFingerprintRef.current = null;
    } catch (err) {
      const isConnectionError = err.message
        ?.toLowerCase()
        .includes("failed to fetch");

      setPaymentResult({
        amountPaise,
        requestedAmountPaise: amountPaise,
        backendAmountMismatch: false,
        isBackendAmount: false,
        receiverUPIID: receiverUPIID.trim(),
        transactionID: generateID(),
        isBackendTransactionID: false,
        status: isConnectionError ? "NOT CONFIRMED" : "FAILED",
        message: isConnectionError
          ? "Could not contact the server. Check transaction history before trying again."
          : err.message || "The payment request failed.",
      });

      setStep("result");
    } finally {
      setLoading(false);
    }
  };

  // Reset the form for another payment.
  const handleAnotherPayment = () => {
    setReceiverUPIID("");
    setAmount("");
    setDescription("");
    setError("");
    setPaymentResult(null);
    setRecipientVerified(false);
    setStep("form");

    idempotencyKeyRef.current = null;
    paymentFingerprintRef.current = null;
  };

  const isSuccessful =
    paymentResult && ["SUCCESS", "PROCESSED"].includes(paymentResult.status);

  const isFailed = paymentResult?.status === "FAILED";

  const isReversed = paymentResult?.status === "REVERSED";

  return (
    <div className="min-h-screen bg-[#F7F8F3] text-[#142B3B]">
      {/* Navigation */}
      <nav className="bg-[#142B3B] text-white px-6 py-5">
        <div className="max-w-5xl mx-auto flex justify-between items-center">
          <h1 className="text-2xl font-bold">
            Just<span className="text-[#20BFA9]">Pay</span>
          </h1>

          <button onClick={onBack} className="text-sm hover:text-[#20BFA9]">
            Back to Dashboard
          </button>
        </div>
      </nav>

      {/* Main Content */}
      <main className="max-w-xl mx-auto px-5 py-12">
        <div className="mb-8">
          <h2 className="text-3xl font-bold">Send Money</h2>

          <p className="text-gray-500 mt-2">
            Make a simulated payment using the receiver's UPI ID.
          </p>
        </div>

        <div className="bg-white rounded-3xl shadow-sm p-7">
          {/* STEP 1: PAYMENT FORM */}
          {step === "form" && (
            <>
              <h3 className="text-xl font-bold mb-6">Payment Details</h3>

              <label className="block text-sm font-semibold mb-2">
                Receiver UPI ID
              </label>

              <input
                type="text"
                value={receiverUPIID}
                onChange={(event) => {
                  setReceiverUPIID(event.target.value);
                  setRecipientVerified(false);
                  setError("");
                }}
                placeholder="example@justpay"
                disabled={verifyingRecipient}
                className="w-full border border-gray-300 rounded-xl p-4 mb-3 outline-none focus:border-[#20BFA9]"
              />

              {recipientVerified && (
                <p className="text-green-600 text-sm mb-4">
                  ✓ Recipient UPI ID verified successfully.
                </p>
              )}

              <label className="block text-sm font-semibold mb-2">
                Amount (₹)
              </label>

              <input
                type="number"
                min="0.01"
                max="100000"
                step="0.01"
                value={amount}
                onChange={(event) => setAmount(event.target.value)}
                placeholder="Enter amount"
                disabled={verifyingRecipient}
                className="w-full border border-gray-300 rounded-xl p-4 mb-5 outline-none focus:border-[#20BFA9]"
              />

              <label className="block text-sm font-semibold mb-2">
                Description (Optional)
              </label>

              <input
                type="text"
                value={description}
                onChange={(event) => setDescription(event.target.value)}
                placeholder="What is this payment for?"
                disabled={verifyingRecipient}
                className="w-full border border-gray-300 rounded-xl p-4 mb-5 outline-none focus:border-[#20BFA9]"
              />

              {error && <p className="text-red-600 text-sm mb-4">{error}</p>}

              <button
                onClick={handleReview}
                disabled={verifyingRecipient}
                className="w-full bg-[#20BFA9] text-[#142B3B] font-bold p-4 rounded-xl hover:bg-[#D6E86A] disabled:opacity-60"
              >
                {verifyingRecipient ? "Verifying UPI ID..." : "Review Payment"}
              </button>
            </>
          )}

          {/* STEP 2: REVIEW PAYMENT */}
          {step === "review" && (
            <>
              <h3 className="text-xl font-bold mb-6">Review Payment</h3>

              <div className="bg-[#F7F8F3] rounded-2xl p-6 space-y-4">
                <div>
                  <p className="text-gray-500 text-sm">You are paying</p>

                  <p className="text-4xl font-bold mt-2">
                    {formatAmount(Math.round(Number(amount) * 100))}
                  </p>
                </div>

                <div className="border-t border-gray-200 pt-4">
                  <p className="text-gray-500 text-sm">Verified receiver</p>

                  <p className="font-semibold break-all">{receiverUPIID}</p>

                  <p className="text-green-600 text-xs mt-1">
                    ✓ UPI ID verified
                  </p>
                </div>

                <div>
                  <p className="text-gray-500 text-sm">Description</p>

                  <p>{description.trim() || "No description"}</p>
                </div>
              </div>

              <p className="text-sm text-gray-500 my-5">
                This is a simulated payment. No real money will be transferred.
              </p>

              {error && <p className="text-red-600 text-sm mb-4">{error}</p>}

              <button
                onClick={handlePayment}
                disabled={loading || !recipientVerified}
                className="w-full bg-[#20BFA9] text-[#142B3B] font-bold p-4 rounded-xl hover:bg-[#D6E86A] disabled:opacity-60"
              >
                {loading ? "Processing Payment..." : "Confirm Payment"}
              </button>

              <button
                onClick={() => {
                  setError("");
                  setStep("form");
                }}
                disabled={loading}
                className="w-full mt-3 border border-gray-300 p-4 rounded-xl font-semibold"
              >
                Edit Details
              </button>
            </>
          )}

          {/* STEP 3: PAYMENT RESULT */}
          {step === "result" && paymentResult && (
            <div className="text-center">
              <div
                className={`w-16 h-16 rounded-full flex items-center justify-center text-3xl font-bold mx-auto mb-5 ${
                  isSuccessful
                    ? "bg-green-100 text-green-600"
                    : isFailed
                      ? "bg-red-100 text-red-600"
                      : "bg-yellow-100 text-yellow-700"
                }`}
              >
                {isSuccessful ? "✓" : isFailed ? "✕" : "!"}
              </div>

              <h3 className="text-2xl font-bold">
                {isSuccessful
                  ? "Payment Successful"
                  : isFailed
                    ? "Payment Failed"
                    : isReversed
                      ? "Payment Reversed"
                      : "Payment Not Confirmed"}
              </h3>

              <p className="text-gray-500 mt-2">{paymentResult.message}</p>

              {/* Actual backend transaction amount */}
              <p className="text-4xl font-bold mt-7">
                {formatAmount(paymentResult.amountPaise)}
              </p>

              {paymentResult.backendAmountMismatch && (
                <div className="mt-4 bg-red-50 border border-red-200 rounded-xl p-4 text-left">
                  <p className="text-red-700 font-semibold text-sm">
                    Amount discrepancy detected
                  </p>

                  <p className="text-red-600 text-sm mt-2">
                    Amount entered:{" "}
                    {formatAmount(paymentResult.requestedAmountPaise)}
                  </p>

                  <p className="text-red-600 text-sm">
                    Amount recorded by backend:{" "}
                    {formatAmount(paymentResult.amountPaise)}
                  </p>

                  <p className="text-red-700 text-xs mt-2">
                    Please check your wallet balance and transaction history.
                  </p>
                </div>
              )}

              {!paymentResult.isBackendAmount && isSuccessful && (
                <p className="text-yellow-700 text-xs mt-2">
                  The backend did not return the transaction amount. The
                  displayed amount is the requested amount.
                </p>
              )}

              <div className="bg-[#F7F8F3] rounded-2xl p-5 mt-7 text-left space-y-4">
                <div>
                  <p className="text-gray-500 text-sm">Receiver</p>

                  <p className="font-semibold break-all">
                    {paymentResult.receiverUPIID}
                  </p>
                </div>

                <div>
                  <p className="text-gray-500 text-sm">
                    Transaction / Reference ID
                  </p>

                  <p className="font-semibold break-all">
                    {paymentResult.transactionID}
                  </p>

                  {!paymentResult.isBackendTransactionID && (
                    <p className="text-xs text-gray-500 mt-1">
                      Local reference only; not a backend transaction ID.
                    </p>
                  )}
                </div>

                <div>
                  <p className="text-gray-500 text-sm">Payment Status</p>

                  <p
                    className={`font-bold ${
                      isSuccessful
                        ? "text-green-600"
                        : isFailed
                          ? "text-red-600"
                          : "text-yellow-700"
                    }`}
                  >
                    {paymentResult.status}
                  </p>
                </div>
              </div>

              <button
                onClick={handleAnotherPayment}
                className="w-full mt-7 bg-[#20BFA9] text-[#142B3B] font-bold p-4 rounded-xl hover:bg-[#D6E86A]"
              >
                Make Another Payment
              </button>

              <button
                onClick={onBack}
                className="w-full mt-3 border border-gray-300 p-4 rounded-xl font-semibold"
              >
                Back to Dashboard
              </button>
            </div>
          )}
        </div>

        <p className="text-center text-gray-400 text-xs mt-6">
          Just Pay · Simulated Payment System
        </p>
      </main>
    </div>
  );
}

export default SendMoney;
