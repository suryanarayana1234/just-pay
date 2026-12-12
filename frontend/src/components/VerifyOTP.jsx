import { useState, useEffect } from "react";
import {
  verifyResetOTP,
  requestPasswordReset,
  verifyRegistrationOTP,
} from "../services/api";

function VerifyOTP({ email, onOTPVerified, onBack, mode = "passwordReset" }) {
  const [otp, setOtp] = useState("");
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [loading, setLoading] = useState(false);
  const [resending, setResending] = useState(false);

  const [timeLeft, setTimeLeft] = useState(300);
  const [resendCooldown, setResendCooldown] = useState(30);

  const isRegistration = mode === "registration";

  useEffect(() => {
    if (timeLeft <= 0) return;

    const timer = setInterval(() => {
      setTimeLeft((previous) => Math.max(0, previous - 1));
    }, 1000);

    return () => clearInterval(timer);
  }, [timeLeft]);

  useEffect(() => {
    if (resendCooldown <= 0) return;

    const timer = setInterval(() => {
      setResendCooldown((previous) => Math.max(0, previous - 1));
    }, 1000);

    return () => clearInterval(timer);
  }, [resendCooldown]);

  const minutes = Math.floor(timeLeft / 60);
  const seconds = timeLeft % 60;

  async function handleSubmit(e) {
    e.preventDefault();
    setError("");
    setMessage("");

    if (!/^\d{6}$/.test(otp)) {
      setError("Please enter the 6-digit OTP.");
      return;
    }

    if (timeLeft === 0) {
      setError("OTP expired. Please try again.");
      return;
    }

    try {
      setLoading(true);

      if (isRegistration) {
        await verifyRegistrationOTP(email, otp);
        onOTPVerified();
      } else {
        await verifyResetOTP(email, otp);
        onOTPVerified(otp);
      }
    } catch (err) {
      setError(err.message || "Invalid or expired OTP.");
    } finally {
      setLoading(false);
    }
  }

  async function handleResendOTP() {
    setError("");
    setMessage("");

    try {
      setResending(true);

      await requestPasswordReset(email);

      setOtp("");
      setTimeLeft(300);
      setResendCooldown(30);
      setMessage("A new OTP has been sent to your email.");
    } catch (err) {
      setError(err.message || "Unable to resend OTP.");
    } finally {
      setResending(false);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-[#F7F8F3] px-4">
      <div className="w-full max-w-md rounded-2xl bg-white p-8 shadow-lg">
        <h1 className="mb-2 text-3xl font-bold text-[#142B3B]">
          {isRegistration ? "Verify Your Email" : "Verify OTP"}
        </h1>

        <p className="mb-6 text-gray-600">
          Enter the 6-digit OTP sent to {email}.
        </p>

        <div className="mb-4 text-center">
          <p className="text-sm text-gray-500">OTP expires in</p>
          <p className="text-2xl font-bold text-[#142B3B]">
            {String(minutes).padStart(2, "0")}:
            {String(seconds).padStart(2, "0")}
          </p>
        </div>

        <form onSubmit={handleSubmit}>
          <label className="mb-2 block font-medium text-[#142B3B]">
            One-Time Password
          </label>

          <input
            type="text"
            inputMode="numeric"
            maxLength={6}
            value={otp}
            onChange={(e) => setOtp(e.target.value.replace(/\D/g, ""))}
            placeholder="Enter 6-digit OTP"
            className="mb-4 w-full rounded-lg border border-gray-300 px-4 py-3 text-center text-xl tracking-widest outline-none focus:border-[#20BFA9]"
          />

          {error && <p className="mb-4 text-sm text-red-600">{error}</p>}

          {message && <p className="mb-4 text-sm text-green-600">{message}</p>}

          <button
            type="submit"
            disabled={loading || timeLeft === 0}
            className="w-full rounded-lg bg-[#20BFA9] py-3 font-semibold text-white hover:opacity-90 disabled:opacity-50"
          >
            {loading ? "Verifying..." : "Verify OTP"}
          </button>
        </form>

        {!isRegistration && (
          <div className="mt-5 text-center">
            <button
              type="button"
              onClick={handleResendOTP}
              disabled={resending || resendCooldown > 0}
              className="font-medium text-[#159B89] disabled:text-gray-400"
            >
              {resending
                ? "Sending..."
                : resendCooldown > 0
                  ? `Resend OTP in ${resendCooldown}s`
                  : "Resend OTP"}
            </button>
          </div>
        )}

        {isRegistration && timeLeft === 0 && (
          <p className="mt-4 text-center text-sm text-gray-600">
            Your OTP has expired. Go back and submit your registration again to
            request a new OTP.
          </p>
        )}

        <button
          type="button"
          onClick={onBack}
          className="mt-5 w-full text-center font-medium text-[#142B3B] hover:underline"
        >
          Back
        </button>
      </div>
    </div>
  );
}

export default VerifyOTP;
