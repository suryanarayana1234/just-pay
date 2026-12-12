import { useEffect, useState } from "react";
import { getPaymentHistory } from "../services/api";

const PAGE_SIZE = 20;
const LOOKAHEAD_LIMIT = PAGE_SIZE + 1;

const filters = [
  { label: "All", value: "ALL" },
  { label: "Sent", value: "SENT" },
  { label: "Received", value: "RECEIVED" },
  { label: "Wallet Top-ups", value: "WALLET_TOPUP" },
  { label: "Reversed", value: "REVERSED" },
];

// Get today's date using Indian Standard Time.
function getISTToday() {
  const parts = new Intl.DateTimeFormat("en", {
    timeZone: "Asia/Kolkata",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(new Date());

  const values = {};

  parts.forEach((part) => {
    values[part.type] = part.value;
  });

  return `${values.year}-${values.month}-${values.day}`;
}

// Generate date string from UTC date parts.
function formatUTCDate(date) {
  const year = date.getUTCFullYear();
  const month = String(date.getUTCMonth() + 1).padStart(2, "0");
  const day = String(date.getUTCDate()).padStart(2, "0");

  return `${year}-${month}-${day}`;
}

// Get the previous month's date range.
function getPreviousMonthRange() {
  const today = getISTToday();
  const [year, month] = today.split("-").map(Number);

  const firstDay = new Date(Date.UTC(year, month - 2, 1));
  const lastDay = new Date(Date.UTC(year, month - 1, 0));

  return {
    from: formatUTCDate(firstDay),
    to: formatUTCDate(lastDay),
  };
}

// Format paise into Indian rupees.
function formatAmount(amountPaise) {
  const amount = Number(amountPaise);

  if (!Number.isFinite(amount)) {
    return "₹0.00";
  }

  return `₹${(amount / 100).toLocaleString("en-IN", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;
}

// Format transaction date.
function formatDate(dateValue) {
  const date = new Date(dateValue);

  if (Number.isNaN(date.getTime())) {
    return "Date unavailable";
  }

  return date.toLocaleString("en-IN", {
    timeZone: "Asia/Kolkata",
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });
}

// Determine transaction category.
function getCategory(transaction) {
  if (transaction.status === "REVERSED") {
    return "REVERSED";
  }

  if (
    transaction.type === "WALLET_TOPUP" ||
    transaction.direction === "WALLET_TOPUP"
  ) {
    return "WALLET_TOPUP";
  }

  if (transaction.direction === "SENT") {
    return "SENT";
  }

  if (transaction.direction === "RECEIVED") {
    return "RECEIVED";
  }

  return "OTHER";
}

// Transaction title.
function getTitle(transaction) {
  const category = getCategory(transaction);

  switch (category) {
    case "SENT":
      return "Money Sent";
    case "RECEIVED":
      return "Money Received";
    case "WALLET_TOPUP":
      return "Wallet Top-up";
    case "REVERSED":
      return "Payment Reversed";
    default:
      return transaction.description || "Transaction";
  }
}

// Transaction icon.
function getIcon(transaction) {
  const category = getCategory(transaction);

  switch (category) {
    case "SENT":
      return "↗";
    case "RECEIVED":
      return "↙";
    case "WALLET_TOPUP":
      return "₹";
    case "REVERSED":
      return "↶";
    default:
      return "•";
  }
}

// Amount color.
function getAmountColor(transaction) {
  const category = getCategory(transaction);

  if (category === "SENT") return "text-red-600";

  if (category === "RECEIVED" || category === "WALLET_TOPUP") {
    return "text-green-600";
  }

  return "text-gray-700";
}

// Amount prefix.
function getAmountPrefix(transaction) {
  const category = getCategory(transaction);

  if (category === "SENT") return "−";

  if (category === "RECEIVED" || category === "WALLET_TOPUP") {
    return "+";
  }

  return "";
}

// Status badge.
function getStatusStyle(status) {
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

function History({ onBack, accessToken }) {
  const [transactions, setTransactions] = useState([]);

  // Transaction category filter.
  const [activeFilter, setActiveFilter] = useState("ALL");

  // Date filter.
  const [activeDateFilter, setActiveDateFilter] = useState("ALL");

  const [appliedFromDate, setAppliedFromDate] = useState("");
  const [appliedToDate, setAppliedToDate] = useState("");

  // Custom date inputs.
  const today = getISTToday();

  const [customFromDate, setCustomFromDate] = useState(today);
  const [customToDate, setCustomToDate] = useState(today);
  const [showCustomDates, setShowCustomDates] = useState(false);
  const [dateError, setDateError] = useState("");

  // Pagination.
  const [offset, setOffset] = useState(0);
  const [hasNextPage, setHasNextPage] = useState(false);

  // Loading and error.
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [refreshKey, setRefreshKey] = useState(0);

  // Fetch history from Go backend.
  useEffect(() => {
    let isMounted = true;

    async function fetchHistory() {
      if (!accessToken) {
        setTransactions([]);
        setError("Please log in again.");
        setLoading(false);
        return;
      }

      setLoading(true);
      setError("");

      try {
        const result = await getPaymentHistory(
          accessToken,
          LOOKAHEAD_LIMIT,
          offset,
          appliedFromDate,
          appliedToDate,
        );

        const records = Array.isArray(result.transactions)
          ? result.transactions
          : [];

        if (isMounted) {
          setHasNextPage(records.length > PAGE_SIZE);
          setTransactions(records.slice(0, PAGE_SIZE));
        }
      } catch (err) {
        if (isMounted) {
          setError(err.message || "Unable to load transaction history.");
          setTransactions([]);
          setHasNextPage(false);
        }
      } finally {
        if (isMounted) {
          setLoading(false);
        }
      }
    }

    fetchHistory();

    return () => {
      isMounted = false;
    };
  }, [accessToken, offset, refreshKey, appliedFromDate, appliedToDate]);

  // Apply date presets.
  function handleDatePreset(preset) {
    setDateError("");
    setOffset(0);
    setShowCustomDates(false);
    setActiveDateFilter(preset);

    const currentDate = getISTToday();
    const [year, month] = currentDate.split("-").map(Number);

    if (preset === "ALL") {
      setAppliedFromDate("");
      setAppliedToDate("");
    }

    if (preset === "TODAY") {
      setAppliedFromDate(currentDate);
      setAppliedToDate(currentDate);
    }

    if (preset === "THIS_MONTH") {
      setAppliedFromDate(`${year}-${String(month).padStart(2, "0")}-01`);
      setAppliedToDate(currentDate);
    }

    if (preset === "PREVIOUS_MONTH") {
      const range = getPreviousMonthRange();

      setAppliedFromDate(range.from);
      setAppliedToDate(range.to);
    }

    if (preset === "CUSTOM") {
      setShowCustomDates(true);
    }
  }

  // Apply custom date range.
  function handleCustomDateApply() {
    setDateError("");

    if (!customFromDate || !customToDate) {
      setDateError("Please select both dates.");
      return;
    }

    if (customFromDate > customToDate) {
      setDateError("From date cannot be after the To date.");
      return;
    }

    if (customToDate > getISTToday()) {
      setDateError("Future dates cannot be selected.");
      return;
    }

    setAppliedFromDate(customFromDate);
    setAppliedToDate(customToDate);

    setActiveDateFilter("CUSTOM");
    setOffset(0);
    setShowCustomDates(false);
  }

  // Filter the current page by transaction category.
  const filteredTransactions =
    activeFilter === "ALL"
      ? transactions
      : transactions.filter(
          (transaction) => getCategory(transaction) === activeFilter,
        );

  // Category counts for the currently loaded page.
  const sentCount = transactions.filter(
    (transaction) => getCategory(transaction) === "SENT",
  ).length;

  const receivedCount = transactions.filter(
    (transaction) => getCategory(transaction) === "RECEIVED",
  ).length;

  const topUpCount = transactions.filter(
    (transaction) => getCategory(transaction) === "WALLET_TOPUP",
  ).length;

  const reversedCount = transactions.filter(
    (transaction) => getCategory(transaction) === "REVERSED",
  ).length;

  // Pagination calculations.
  const currentPage = Math.floor(offset / PAGE_SIZE) + 1;
  const firstTransaction = transactions.length > 0 ? offset + 1 : 0;
  const lastTransaction = offset + transactions.length;

  function handleNextPage() {
    if (!loading && hasNextPage) {
      setOffset((previous) => previous + PAGE_SIZE);
    }
  }

  function handlePreviousPage() {
    if (!loading && offset > 0) {
      setOffset((previous) => Math.max(0, previous - PAGE_SIZE));
    }
  }

  function handleRefresh() {
    if (!loading) {
      setRefreshKey((previous) => previous + 1);
    }
  }

  const datePresetButtons = [
    { label: "All", value: "ALL" },
    { label: "Today", value: "TODAY" },
    { label: "This Month", value: "THIS_MONTH" },
    { label: "Previous Month", value: "PREVIOUS_MONTH" },
    { label: "Custom Range", value: "CUSTOM" },
  ];

  return (
    <div className="min-h-screen bg-[#F7F8F3] text-[#142B3B]">
      {/* Header */}
      <header className="bg-[#142B3B] text-white px-6 py-5">
        <div className="max-w-6xl mx-auto flex justify-between items-center">
          <h1 className="text-2xl font-bold">
            Just<span className="text-[#20BFA9]">Pay</span>
          </h1>

          <button
            onClick={onBack}
            className="border border-gray-400 px-4 py-2 rounded-xl hover:bg-white hover:text-[#142B3B]"
          >
            ← Dashboard
          </button>
        </div>
      </header>

      <main className="max-w-6xl mx-auto px-6 py-10">
        {/* Page Title */}
        <div className="flex flex-wrap justify-between items-center gap-4 mb-8">
          <div>
            <p className="text-gray-500 text-sm">Your account activity</p>

            <h2 className="text-3xl font-bold mt-1">Transaction History</h2>

            <p className="text-gray-500 mt-2">
              View and track your Just Pay transactions.
            </p>
          </div>

          <button
            onClick={handleRefresh}
            disabled={loading}
            className="bg-[#20BFA9] text-[#142B3B] px-5 py-3 rounded-xl font-semibold hover:bg-[#D6E86A] disabled:opacity-50"
          >
            {loading ? "Loading..." : "↻ Refresh"}
          </button>
        </div>

        {/* Transaction Summary */}
        <section className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
          {[
            { label: "Money Sent", count: sentCount },
            { label: "Money Received", count: receivedCount },
            { label: "Wallet Top-ups", count: topUpCount },
            { label: "Reversed", count: reversedCount },
          ].map((item) => (
            <div
              key={item.label}
              className="bg-white rounded-2xl p-5 shadow-sm"
            >
              <p className="text-sm text-gray-500">{item.label}</p>

              <h3 className="text-2xl font-bold mt-2">{item.count}</h3>
            </div>
          ))}
        </section>

        {/* Date Range Filter */}
        <section className="bg-white rounded-2xl shadow-sm p-5 mb-6">
          <h3 className="font-bold text-lg mb-2">Filter by Date</h3>

          <p className="text-sm text-gray-500 mb-4">
            Choose a date range to view your transactions.
          </p>

          <div className="flex flex-wrap gap-3">
            {datePresetButtons.map((preset) => (
              <button
                key={preset.value}
                onClick={() => handleDatePreset(preset.value)}
                className={`px-4 py-2 rounded-xl text-sm font-semibold transition ${
                  activeDateFilter === preset.value
                    ? "bg-[#142B3B] text-white"
                    : "bg-gray-100 text-gray-600 hover:bg-[#E9F8F5]"
                }`}
              >
                {preset.label}
              </button>
            ))}
          </div>

          {/* Custom Dates */}
          {showCustomDates && (
            <div className="mt-6 border-t border-gray-100 pt-5">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-semibold mb-2">
                    From Date
                  </label>

                  <input
                    type="date"
                    value={customFromDate}
                    max={getISTToday()}
                    onChange={(event) => setCustomFromDate(event.target.value)}
                    className="w-full border border-gray-300 rounded-xl px-4 py-3 outline-none focus:border-[#20BFA9]"
                  />
                </div>

                <div>
                  <label className="block text-sm font-semibold mb-2">
                    To Date
                  </label>

                  <input
                    type="date"
                    value={customToDate}
                    min={customFromDate || undefined}
                    max={getISTToday()}
                    onChange={(event) => setCustomToDate(event.target.value)}
                    className="w-full border border-gray-300 rounded-xl px-4 py-3 outline-none focus:border-[#20BFA9]"
                  />
                </div>
              </div>

              {dateError && (
                <p className="text-red-600 text-sm mt-3">{dateError}</p>
              )}

              <button
                onClick={handleCustomDateApply}
                className="mt-4 bg-[#20BFA9] text-[#142B3B] px-6 py-3 rounded-xl font-semibold hover:bg-[#D6E86A]"
              >
                Apply Date Range
              </button>
            </div>
          )}

          {/* Active Date Range */}
          {!showCustomDates && (
            <p className="text-xs text-gray-500 mt-4">
              {appliedFromDate && appliedToDate
                ? `Selected period: ${appliedFromDate} to ${appliedToDate} (IST)`
                : "Showing transactions from all dates."}
            </p>
          )}
        </section>

        {/* Transaction Category Filter */}
        <section className="bg-white rounded-2xl shadow-sm p-5 mb-6">
          <h3 className="font-bold mb-4">Filter by Transaction Type</h3>

          <div className="flex flex-wrap gap-3">
            {filters.map((filter) => (
              <button
                key={filter.value}
                onClick={() => setActiveFilter(filter.value)}
                className={`px-4 py-2 rounded-xl text-sm font-semibold transition ${
                  activeFilter === filter.value
                    ? "bg-[#142B3B] text-white"
                    : "bg-gray-100 text-gray-600 hover:bg-[#E9F8F5]"
                }`}
              >
                {filter.label}
              </button>
            ))}
          </div>
        </section>

        {/* Transaction List */}
        <section className="bg-white rounded-2xl shadow-sm p-6">
          <div className="flex justify-between items-center mb-5">
            <h3 className="text-xl font-bold">
              {activeFilter === "ALL"
                ? "All Transactions"
                : filters.find((item) => item.value === activeFilter)?.label ||
                  "Transactions"}
            </h3>

            <span className="text-sm text-gray-500">
              {filteredTransactions.length} shown
            </span>
          </div>

          {loading ? (
            <div className="py-12 text-center">
              <p className="text-gray-500">Loading your transactions...</p>
            </div>
          ) : error ? (
            <div className="py-12 text-center">
              <p className="text-red-600">{error}</p>

              <button
                onClick={handleRefresh}
                className="mt-4 text-[#20BFA9] font-semibold"
              >
                Try Again
              </button>
            </div>
          ) : filteredTransactions.length === 0 ? (
            <div className="py-12 text-center">
              <div className="text-5xl mb-4">▤</div>

              <h4 className="font-semibold text-lg">No transactions found</h4>

              <p className="text-gray-500 text-sm mt-2">
                Try another filter or select a different date range.
              </p>
            </div>
          ) : (
            <div className="divide-y divide-gray-100">
              {filteredTransactions.map((transaction) => {
                const category = getCategory(transaction);

                return (
                  <div
                    key={transaction.id}
                    className="py-5 flex flex-wrap justify-between items-center gap-4"
                  >
                    <div className="flex items-center gap-4 min-w-0">
                      <div className="w-12 h-12 shrink-0 rounded-full bg-[#E9F8F5] text-[#20BFA9] flex items-center justify-center text-2xl font-bold">
                        {getIcon(transaction)}
                      </div>

                      <div className="min-w-0">
                        <h4 className="font-bold">{getTitle(transaction)}</h4>

                        <p className="text-sm text-gray-500 mt-1 break-all">
                          {transaction.description || "Just Pay transaction"}
                        </p>

                        <p className="text-xs text-gray-400 mt-1">
                          {formatDate(transaction.created_at)}
                        </p>

                        <p className="text-xs text-gray-400 mt-1">
                          ID: {transaction.id}
                        </p>
                      </div>
                    </div>

                    <div className="text-right shrink-0">
                      <p
                        className={`text-lg font-bold ${getAmountColor(transaction)}`}
                      >
                        {getAmountPrefix(transaction)}
                        {formatAmount(transaction.amount_paise)}
                      </p>

                      <span
                        className={`inline-block mt-2 px-3 py-1 rounded-full text-xs font-semibold ${getStatusStyle(transaction.status)}`}
                      >
                        {transaction.status}
                      </span>

                      {category === "REVERSED" && (
                        <p className="text-xs text-gray-500 mt-1">
                          Original payment reversed
                        </p>
                      )}
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </section>

        {/* Pagination */}
        {!loading && !error && transactions.length > 0 && (
          <section className="mt-6 bg-white rounded-2xl shadow-sm p-5">
            <div className="flex flex-col sm:flex-row justify-between items-center gap-4">
              <p className="text-sm text-gray-500">
                Showing{" "}
                <span className="font-semibold text-[#142B3B]">
                  {firstTransaction}–{lastTransaction}
                </span>{" "}
                transactions on this page
              </p>

              <div className="flex items-center gap-3">
                <button
                  onClick={handlePreviousPage}
                  disabled={offset === 0 || loading}
                  className="px-5 py-2 rounded-xl border border-gray-300 font-semibold text-sm hover:bg-[#E9F8F5] disabled:opacity-40 disabled:cursor-not-allowed"
                >
                  ← Previous
                </button>

                <span className="text-sm font-semibold">
                  Page {currentPage}
                </span>

                <button
                  onClick={handleNextPage}
                  disabled={!hasNextPage || loading}
                  className="px-5 py-2 rounded-xl bg-[#20BFA9] text-[#142B3B] font-semibold text-sm hover:bg-[#D6E86A] disabled:opacity-40 disabled:cursor-not-allowed"
                >
                  Next →
                </button>
              </div>
            </div>
          </section>
        )}

        <p className="text-center text-xs text-gray-400 mt-6">
          Date filters use Indian Standard Time (IST).
        </p>

        <p className="text-center text-xs text-gray-400 mt-3">
          Just Pay is a simulated payment application. No real money or bank
          transactions are involved.
        </p>
      </main>
    </div>
  );
}

export default History;
