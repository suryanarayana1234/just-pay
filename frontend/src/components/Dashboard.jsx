import { useEffect, useState } from "react";
import {
  getAccountBalance,
  topUpWallet,
  getPaymentHistory,
} from "../services/api";

// Format paise into Indian rupee currency
function formatTransactionAmount(amountPaise) {
  const amount = Number(amountPaise);

  if (!Number.isFinite(amount)) {
    return "₹0.00";
  }

  return `₹${(amount / 100).toLocaleString("en-IN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

// Get a readable transaction title
function getTransactionTitle(transaction) {
  if (transaction.status === "REVERSED") {
    return "Payment reversed";
  }

  if (
    transaction.type === "WALLET_TOPUP" ||
    transaction.direction === "WALLET_TOPUP"
  ) {
    return "Wallet top-up";
  }

  if (transaction.direction === "SENT") {
    return "Money sent";
  }

  if (transaction.direction === "RECEIVED") {
    return "Money received";
  }

  return transaction.description || "Transaction";
}

// Format transaction date and time
function formatTransactionDate(dateValue) {
  const date = new Date(dateValue);

  if (Number.isNaN(date.getTime())) {
    return "Date unavailable";
  }

  return date.toLocaleString("en-IN", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });
}

// Determine transaction icon
function getTransactionIcon(transaction) {
  if (transaction.status === "REVERSED") {
    return "↶";
  }

  if (transaction.direction === "SENT") {
    return "↗";
  }

  if (
    transaction.direction === "RECEIVED" ||
    transaction.direction === "WALLET_TOPUP" ||
    transaction.type === "WALLET_TOPUP"
  ) {
    return "↙";
  }

  return "₹";
}

// Determine transaction amount color
function getTransactionAmountColor(transaction) {
  if (transaction.status === "REVERSED") {
    return "text-gray-600";
  }

  if (transaction.direction === "SENT") {
    return "text-red-600";
  }

  if (
    transaction.direction === "RECEIVED" ||
    transaction.direction === "WALLET_TOPUP" ||
    transaction.type === "WALLET_TOPUP"
  ) {
    return "text-green-600";
  }

  return "text-gray-700";
}

// Determine transaction amount prefix
function getTransactionAmountPrefix(transaction) {
  if (transaction.status === "REVERSED") {
    return "";
  }

  if (transaction.direction === "SENT") {
    return "−";
  }

  if (
    transaction.direction === "RECEIVED" ||
    transaction.direction === "WALLET_TOPUP" ||
    transaction.type === "WALLET_TOPUP"
  ) {
    return "+";
  }

  return "";
}

// Determine transaction status badge style
function getTransactionStatusStyle(status) {
  switch (status) {
    case "COMPLETED":
      return "bg-green-100 text-green-700";

    case "REVERSED":
      return "bg-orange-100 text-orange-700";

    case "PENDING":
      return "bg-yellow-100 text-yellow-700";

    case "FAILED":
      return "bg-red-100 text-red-700";

    default:
      return "bg-gray-100 text-gray-600";
  }
}

function Dashboard({
  user,
  onSendMoney,
  onScanPay,
  onSettings,
  onProfile,
  onRewards,
  onHistory,
  accessToken,
}) {
  const [balance, setBalance] = useState(null);
  const [balanceError, setBalanceError] = useState("");
  const [loadingBalance, setLoadingBalance] = useState(true);

  // Recent transaction states
  const [recentTransactions, setRecentTransactions] = useState([]);
  const [loadingTransactions, setLoadingTransactions] = useState(true);
  const [transactionsError, setTransactionsError] = useState("");
  const [historyRefreshKey, setHistoryRefreshKey] = useState(0);

  // Add Money states
  const [topUpAmount, setTopUpAmount] = useState("");
  const [topUpLoading, setTopUpLoading] = useState(false);
  const [topUpMessage, setTopUpMessage] = useState("");
  const [topUpError, setTopUpError] = useState("");

  // Get the logged-in user's name
  const displayName =
    user?.full_name?.trim() ||
    user?.fullName?.trim() ||
    user?.FullName?.trim() ||
    "User";

  const avatarInitial = displayName.charAt(0).toUpperCase();

  // Fetch account balance from Go backend
  useEffect(() => {
    let isMounted = true;

    async function fetchBalance() {
      setLoadingBalance(true);
      setBalanceError("");

      try {
        const result = await getAccountBalance(accessToken);

        let balanceInRupees;

        if (
          result.balance_rupees !== undefined &&
          result.balance_rupees !== null
        ) {
          balanceInRupees = Number(result.balance_rupees);
        } else if (
          result.balance_paise !== undefined &&
          result.balance_paise !== null
        ) {
          balanceInRupees = Number(result.balance_paise) / 100;
        } else {
          throw new Error(
            "Balance information was not found in the API response.",
          );
        }

        if (!Number.isFinite(balanceInRupees)) {
          throw new Error("The backend returned an invalid balance.");
        }

        if (isMounted) {
          setBalance(balanceInRupees);
        }
      } catch (error) {
        if (isMounted) {
          setBalanceError(error.message || "Unable to load balance.");
          setBalance(null);
        }
      } finally {
        if (isMounted) {
          setLoadingBalance(false);
        }
      }
    }

    if (accessToken) {
      fetchBalance();
    } else {
      setLoadingBalance(false);
      setBalanceError("Please log in to view your balance.");
    }

    return () => {
      isMounted = false;
    };
  }, [accessToken]);

  // Fetch recent transactions from Go backend
  useEffect(() => {
    let isMounted = true;

    async function fetchRecentTransactions() {
      setLoadingTransactions(true);
      setTransactionsError("");

      try {
        const result = await getPaymentHistory(accessToken);

        const transactions = Array.isArray(result.transactions)
          ? result.transactions
          : [];

        if (isMounted) {
          setRecentTransactions(transactions.slice(0, 5));
        }
      } catch (error) {
        if (isMounted) {
          setTransactionsError(
            error.message || "Unable to load recent transactions.",
          );
        }
      } finally {
        if (isMounted) {
          setLoadingTransactions(false);
        }
      }
    }

    if (accessToken) {
      fetchRecentTransactions();
    } else {
      setLoadingTransactions(false);
      setTransactionsError("Please log in to view transactions.");
    }

    return () => {
      isMounted = false;
    };
  }, [accessToken, historyRefreshKey]);

  // Add money to wallet
  async function handleTopUp(event) {
    event.preventDefault();

    setTopUpMessage("");
    setTopUpError("");

    const amount = Number(topUpAmount);

    if (!Number.isFinite(amount) || amount <= 0) {
      setTopUpError("Enter a valid amount.");
      return;
    }

    const amountPaise = Math.round(amount * 100);

    if (!Number.isSafeInteger(amountPaise) || amountPaise <= 0) {
      setTopUpError("Please enter a valid amount.");
      return;
    }

    if (!accessToken) {
      setTopUpError("Please log in again.");
      return;
    }

    setTopUpLoading(true);

    try {
      const idempotencyKey = crypto.randomUUID();

      await topUpWallet(accessToken, amountPaise, idempotencyKey);

      setTopUpMessage("Money added successfully!");
      setTopUpAmount("");

      // Refresh recent transactions
      setHistoryRefreshKey((previous) => previous + 1);

      // Fetch updated balance from backend
      const result = await getAccountBalance(accessToken);

      const updatedBalance =
        result.balance_rupees !== undefined && result.balance_rupees !== null
          ? Number(result.balance_rupees)
          : Number(result.balance_paise) / 100;

      if (!Number.isFinite(updatedBalance)) {
        throw new Error("Unable to read updated wallet balance.");
      }

      setBalance(updatedBalance);
      setBalanceError("");
    } catch (error) {
      setTopUpError(error.message || "Unable to add money.");
    } finally {
      setTopUpLoading(false);
    }
  }

  // Format balance in Indian currency
  const formattedBalance =
    balance !== null
      ? `₹${balance.toLocaleString("en-IN", {
          minimumFractionDigits: 2,
          maximumFractionDigits: 2,
        })}`
      : "₹0.00";

  // Refresh wallet balance
  async function handleRefreshBalance() {
    if (!accessToken) {
      setBalanceError("Please log in again.");
      return;
    }

    try {
      setLoadingBalance(true);
      setBalanceError("");

      const result = await getAccountBalance(accessToken);

      const updatedBalance =
        result.balance_rupees !== undefined && result.balance_rupees !== null
          ? Number(result.balance_rupees)
          : Number(result.balance_paise) / 100;

      if (!Number.isFinite(updatedBalance)) {
        throw new Error("Invalid balance returned.");
      }

      setBalance(updatedBalance);

      // Also refresh recent transactions
      setHistoryRefreshKey((previous) => previous + 1);
    } catch (error) {
      setBalanceError(error.message || "Unable to refresh balance.");
    } finally {
      setLoadingBalance(false);
    }
  }

  return (
    <div className="min-h-screen bg-[#F7F8F3] text-[#142B3B]">
      {/* Navigation */}
      <nav className="bg-[#142B3B] text-white px-6 py-5">
        <div className="max-w-7xl mx-auto flex justify-between items-center">
          <h1 className="text-2xl font-bold">
            Just<span className="text-[#20BFA9]">Pay</span>
          </h1>

          <div className="hidden md:flex gap-8 text-sm">
            <button className="text-[#20BFA9]">Dashboard</button>

            <button onClick={onRewards} className="hover:text-[#20BFA9]">
              Rewards
            </button>

            <button onClick={onHistory} className="hover:text-[#20BFA9]">
              History
            </button>

            <button onClick={onProfile} className="hover:text-[#20BFA9]">
              Profile
            </button>

            <button onClick={onSettings} className="hover:text-[#20BFA9]">
              Settings
            </button>
          </div>

          {/* User avatar */}
          <div className="flex items-center gap-3">
            <div className="bg-[#20BFA9] text-[#142B3B] rounded-full w-10 h-10 flex items-center justify-center font-bold">
              {avatarInitial}
            </div>
          </div>
        </div>
      </nav>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-6 py-10">
        {/* Welcome */}
        <div className="mb-8">
          <p className="text-gray-500">Welcome back,</p>

          <h2 className="text-3xl font-bold mt-1">{displayName} 👋</h2>

          <p className="text-gray-500 mt-2">Manage your money with Just Pay.</p>
        </div>

        {/* Balance Card */}
        <section className="bg-[#142B3B] text-white rounded-3xl p-8 shadow-lg max-w-2xl">
          <p className="text-gray-300">Total Account Balance</p>

          <h2 className="text-4xl font-bold mt-3">
            {loadingBalance
              ? "Loading..."
              : balanceError
                ? "Unable to load balance"
                : formattedBalance}
          </h2>

          {balanceError && (
            <p className="text-red-300 text-sm mt-2">{balanceError}</p>
          )}

          <p className="text-[#20BFA9] text-sm mt-3">● Account Active</p>

          <div className="mt-8 flex flex-wrap gap-4">
            <button
              onClick={onSendMoney}
              className="bg-[#20BFA9] text-[#142B3B] px-6 py-3 rounded-xl font-semibold hover:bg-[#D6E86A]"
            >
              Send Money
            </button>

            <button
              onClick={handleRefreshBalance}
              disabled={loadingBalance}
              className="border border-gray-400 px-6 py-3 rounded-xl hover:bg-white hover:text-[#142B3B] disabled:opacity-50"
            >
              {loadingBalance ? "Refreshing..." : "Refresh Balance"}
            </button>
          </div>
        </section>

        {/* Add Money */}
        <section className="mt-8 bg-white rounded-3xl p-8 shadow-sm max-w-2xl">
          <h3 className="text-2xl font-bold">Add Money</h3>

          <p className="text-gray-500 text-sm mt-2">
            Add funds to your Just Pay wallet using our simulated payment flow.
          </p>

          <form onSubmit={handleTopUp} className="mt-6">
            <label className="block text-sm font-semibold mb-2">
              Enter Amount (₹)
            </label>

            <input
              type="number"
              min="0.01"
              step="0.01"
              placeholder="Enter amount"
              value={topUpAmount}
              onChange={(event) => setTopUpAmount(event.target.value)}
              disabled={topUpLoading}
              className="w-full border border-gray-300 rounded-xl px-4 py-3 outline-none focus:border-[#20BFA9]"
            />

            <button
              type="submit"
              disabled={topUpLoading || !topUpAmount}
              className="mt-4 w-full bg-[#20BFA9] text-[#142B3B] py-3 rounded-xl font-semibold hover:bg-[#D6E86A] disabled:opacity-50"
            >
              {topUpLoading ? "Processing..." : "Add Money"}
            </button>
          </form>

          {topUpMessage && (
            <p className="text-green-600 text-sm mt-4">{topUpMessage}</p>
          )}

          {topUpError && (
            <p className="text-red-600 text-sm mt-4">{topUpError}</p>
          )}

          <p className="text-xs text-gray-400 mt-4">
            Demo only. No real money or bank payment is involved.
          </p>
        </section>

        {/* Quick Actions */}
        <section className="mt-12">
          <h3 className="text-xl font-bold mb-5">Quick Actions</h3>

          <div className="grid grid-cols-2 md:grid-cols-4 gap-5">
            <button
              onClick={onSendMoney}
              className="bg-white p-6 rounded-2xl shadow-sm hover:shadow-md cursor-pointer text-left w-full"
            >
              <div className="text-3xl mb-3">↗</div>
              <h4 className="font-semibold">Send Money</h4>
              <p className="text-sm text-gray-500 mt-1">Pay anyone</p>
            </button>

            <button
              onClick={onProfile}
              className="bg-white p-6 rounded-2xl shadow-sm hover:shadow-md cursor-pointer text-left w-full"
            >
              <div className="text-3xl mb-3">↙</div>

              <h4 className="font-semibold">Receive Money</h4>

              <p className="text-sm text-gray-500 mt-1">
                Show your personal QR code
              </p>
            </button>

            <button
              onClick={onScanPay}
              className="bg-white p-6 rounded-2xl shadow-sm hover:shadow-md cursor-pointer text-left w-full"
            >
              <div className="text-3xl mb-3">▦</div>
              <h4 className="font-semibold">Scan & Pay</h4>
              <p className="text-sm text-gray-500 mt-1">Pay using QR</p>
            </button>
            <button
              onClick={onHistory}
              className="bg-white p-6 rounded-2xl shadow-sm hover:shadow-md text-left"
            >
              <div className="text-3xl mb-3">▤</div>
              <h4 className="font-semibold">Transactions</h4>
              <p className="text-sm text-gray-500 mt-1">View history</p>
            </button>
          </div>
        </section>

        {/* Recent Transactions */}
        <section className="mt-12">
          <div className="flex justify-between items-center mb-5">
            <h3 className="text-xl font-bold">Recent Transactions</h3>

            <button
              onClick={onHistory}
              className="text-[#20BFA9] font-semibold text-sm"
            >
              View All →
            </button>
          </div>

          <div className="bg-white rounded-2xl shadow-sm p-6">
            {loadingTransactions ? (
              <p className="text-gray-500 text-sm">Loading transactions...</p>
            ) : transactionsError ? (
              <p className="text-red-500 text-sm">{transactionsError}</p>
            ) : recentTransactions.length === 0 ? (
              <p className="text-gray-500 text-sm">
                No transactions found. Your transactions will appear here.
              </p>
            ) : (
              <div className="divide-y divide-gray-100">
                {recentTransactions.map((transaction) => {
                  const title = getTransactionTitle(transaction);

                  const amountColor = getTransactionAmountColor(transaction);

                  const amountPrefix = getTransactionAmountPrefix(transaction);

                  const icon = getTransactionIcon(transaction);

                  const statusStyle = getTransactionStatusStyle(
                    transaction.status,
                  );

                  return (
                    <div
                      key={transaction.id}
                      className="py-5 flex items-center justify-between gap-4"
                    >
                      <div className="flex items-center gap-4 min-w-0">
                        <div className="w-11 h-11 rounded-full bg-[#E9F8F5] text-[#20BFA9] flex items-center justify-center text-xl font-bold shrink-0">
                          {icon}
                        </div>

                        <div className="min-w-0">
                          <h4 className="font-semibold">{title}</h4>

                          <p className="text-xs text-gray-500 mt-1 truncate">
                            {transaction.description || "Just Pay transaction"}
                          </p>

                          <p className="text-xs text-gray-400 mt-1">
                            {formatTransactionDate(transaction.created_at)}
                          </p>

                          <span
                            className={`inline-block mt-2 px-2 py-1 rounded-full text-xs font-semibold ${statusStyle}`}
                          >
                            {transaction.status}
                          </span>
                        </div>
                      </div>

                      <div className="text-right shrink-0">
                        <p className={`font-bold ${amountColor}`}>
                          {amountPrefix}
                          {formatTransactionAmount(transaction.amount_paise)}
                        </p>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </section>
      </main>
    </div>
  );
}

export default Dashboard;
