import { useState } from "react";
import { requestPasswordReset } from "../services/api";

function ForgotPassword({ onBackToLogin, onOTPSent }) {
  const [email, setEmail] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  async function handleSubmit(e) {
    e.preventDefault();

    setError("");
    setMessage("");

    if (!email.trim()) {
      setError("Please enter your registered email address.");
      return;
    }

    try {
      setLoading(true);

      const response = await requestPasswordReset(email.trim());

      setMessage(response.message);
      onOTPSent(email.trim());
    } catch (err) {
      setError(err.message || "Unable to send OTP. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-[#F7F8F3] px-4">
      <div className="w-full max-w-md rounded-2xl bg-white p-8 shadow-lg">
        <h1 className="mb-2 text-3xl font-bold text-[#142B3B]">
          Forgot Password?
        </h1>

        <p className="mb-6 text-gray-600">
          Enter your registered email address. We'll send you a password reset
          OTP.
        </p>

        <form onSubmit={handleSubmit}>
          <label className="mb-2 block font-medium text-[#142B3B]">
            Email Address
          </label>

          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="Enter your email"
            className="mb-4 w-full rounded-lg border border-gray-300 px-4 py-3 outline-none focus:border-[#20BFA9]"
            required
          />

          {error && <p className="mb-4 text-sm text-red-600">{error}</p>}

          {message && <p className="mb-4 text-sm text-green-600">{message}</p>}

          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-lg bg-[#20BFA9] py-3 font-semibold text-white hover:opacity-90 disabled:opacity-50"
          >
            {loading ? "Sending OTP..." : "Send OTP"}
          </button>
        </form>

        <button
          onClick={onBackToLogin}
          className="mt-5 w-full text-center font-medium text-[#142B3B] hover:underline"
        >
          Back to Login
        </button>
      </div>
    </div>
  );
}

export default ForgotPassword;
