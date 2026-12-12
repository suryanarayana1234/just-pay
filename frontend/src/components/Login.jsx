import { useState } from "react";
import { loginUser } from "../services/api";
import { Eye, EyeOff } from "lucide-react";

function Login({ onLogin, onRegister, onForgotPassword }) {
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e) {
    e.preventDefault();
    setError("");

    if (!identifier.trim() || !password) {
      setError("Please enter your email or phone number and password.");
      return;
    }

    try {
      setLoading(true);

      const result = await loginUser({
        identifier: identifier.trim(),
        password,
      });

      if (!result.access_token) {
        throw new Error("Login response did not contain an access token.");
      }

      await onLogin(result.access_token);
    } catch (err) {
      setError(err.message || "Unable to log in. Please try again.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="min-h-screen bg-[#F7F8F3] flex items-center justify-center px-5">
      <div className="w-full max-w-md bg-white rounded-3xl shadow-lg p-8">
        <div className="text-center mb-8">
          <h1 className="text-4xl font-bold text-[#142B3B]">
            Just<span className="text-[#20BFA9]">Pay</span>
          </h1>

          <p className="text-gray-500 mt-3">
            Welcome back! Sign in to continue.
          </p>
        </div>

        <form onSubmit={handleSubmit}>
          <label className="block font-semibold mb-2">
            Email Address or Phone Number
          </label>

          <input
            type="text"
            value={identifier}
            onChange={(e) => setIdentifier(e.target.value)}
            placeholder="Email or 10-digit phone number"
            autoComplete="username"
            className="w-full border border-gray-200 rounded-xl p-4 mb-5 outline-none focus:border-[#20BFA9]"
          />

          <div className="flex justify-between items-center mb-2">
            <label className="font-semibold">Password</label>

            <button
              type="button"
              onClick={onForgotPassword}
              className="text-sm text-[#159B89] font-semibold"
            >
              Forgot Password?
            </button>
          </div>

          <div className="relative mb-5">
            <input
              type={showPassword ? "text" : "password"}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Enter your password"
              autoComplete="current-password"
              className="w-full border border-gray-200 rounded-xl p-4 pr-12 outline-none focus:border-[#20BFA9]"
            />

            <button
              type="button"
              onClick={() => setShowPassword(!showPassword)}
              className="absolute right-4 top-1/2 -translate-y-1/2 text-gray-500 hover:text-[#20BFA9]"
              aria-label={showPassword ? "Hide password" : "Show password"}
            >
              {showPassword ? <EyeOff size={20} /> : <Eye size={20} />}
            </button>
          </div>

          {error && <p className="text-red-600 text-sm mb-4">{error}</p>}

          <button
            type="submit"
            disabled={loading}
            className="w-full bg-[#20BFA9] text-[#142B3B] font-bold py-4 rounded-xl hover:bg-[#D6E86A] transition disabled:opacity-50"
          >
            {loading ? "Signing in..." : "Login"}
          </button>
        </form>

        <p className="text-center text-gray-500 mt-7">
          Don't have an account?{" "}
          <button
            type="button"
            onClick={onRegister}
            className="text-[#159B89] font-bold"
          >
            Register
          </button>
        </p>

        <p className="text-center text-xs text-gray-400 mt-6">
          Just Pay - Simulated payment application
        </p>
      </div>
    </div>
  );
}

export default Login;
