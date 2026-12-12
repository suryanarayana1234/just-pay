import { useState } from "react";

import VerifyOTP from "./components/VerifyOTP";
import ResetPassword from "./components/ResetPassword";
import Login from "./components/Login";
import Register from "./components/Register";
import Dashboard from "./components/Dashboard";
import SendMoney from "./components/SendMoney";
import ScanPay from "./components/ScanPay";
import ForgotPassword from "./components/ForgotPassword";

import Profile from "./pages/Profile";
import Rewards from "./pages/Rewards";
import History from "./pages/History";
import Settings from "./pages/Settings";

import { getCurrentUser } from "./services/api";

function App() {
  const [currentPage, setCurrentPage] = useState("login");
  const [accessToken, setAccessToken] = useState(null);
  const [user, setUser] = useState(null);

  const [resetEmail, setResetEmail] = useState("");
  const [resetOTP, setResetOTP] = useState("");

  const [registrationEmail, setRegistrationEmail] = useState("");
  const [scannedUPIID, setScannedUPIID] = useState("");

  async function handleLogin(token) {
    const result = await getCurrentUser(token);

    if (!result.user) {
      throw new Error("Unable to retrieve your user profile.");
    }

    setUser(result.user);
    setAccessToken(token);
    setCurrentPage("dashboard");
  }

  function handleLogout() {
    setAccessToken(null);
    setUser(null);
    setScannedUPIID("");
    setCurrentPage("login");
  }

  function handleNormalSendMoney() {
    setScannedUPIID("");
    setCurrentPage("send");
  }

  function handleScannedUPI(upiID) {
    setScannedUPIID(upiID);
    setCurrentPage("send");
  }

  return (
    <>
      {!accessToken && currentPage === "login" && (
        <Login
          onLogin={handleLogin}
          onRegister={() => setCurrentPage("register")}
          onForgotPassword={() => setCurrentPage("forgotPassword")}
        />
      )}

      {!accessToken && currentPage === "register" && (
        <Register
          onBackToLogin={() => setCurrentPage("login")}
          onOTPSent={(email) => {
            setRegistrationEmail(email);
            setCurrentPage("verifyRegistrationOTP");
          }}
        />
      )}

      {!accessToken && currentPage === "verifyRegistrationOTP" && (
        <VerifyOTP
          email={registrationEmail}
          mode="registration"
          onBack={() => setCurrentPage("register")}
          onOTPVerified={() => {
            setRegistrationEmail("");
            setCurrentPage("login");
          }}
        />
      )}

      {!accessToken && currentPage === "forgotPassword" && (
        <ForgotPassword
          onBackToLogin={() => setCurrentPage("login")}
          onOTPSent={(email) => {
            setResetEmail(email);
            setCurrentPage("verifyOTP");
          }}
        />
      )}

      {!accessToken && currentPage === "verifyOTP" && (
        <VerifyOTP
          email={resetEmail}
          mode="passwordReset"
          onBack={() => setCurrentPage("forgotPassword")}
          onOTPVerified={(otp) => {
            setResetOTP(otp);
            setCurrentPage("resetPassword");
          }}
        />
      )}

      {!accessToken && currentPage === "resetPassword" && (
        <ResetPassword
          email={resetEmail}
          otp={resetOTP}
          onBackToLogin={() => {
            setResetOTP("");
            setResetEmail("");
            setCurrentPage("login");
          }}
        />
      )}

      {accessToken && currentPage === "dashboard" && (
        <Dashboard
          user={user}
          onSendMoney={handleNormalSendMoney}
          onScanPay={() => setCurrentPage("scan")}
          onSettings={() => setCurrentPage("settings")}
          onProfile={() => setCurrentPage("profile")}
          onRewards={() => setCurrentPage("rewards")}
          onHistory={() => setCurrentPage("history")}
          accessToken={accessToken}
        />
      )}

      {accessToken && currentPage === "scan" && (
        <ScanPay
          onBack={() => setCurrentPage("dashboard")}
          onUPIScanned={handleScannedUPI}
        />
      )}

      {accessToken && currentPage === "send" && (
        <SendMoney
          onBack={() => {
            setScannedUPIID("");
            setCurrentPage("dashboard");
          }}
          accessToken={accessToken}
          initialReceiverUPIID={scannedUPIID}
        />
      )}

      {accessToken && currentPage === "profile" && (
        <Profile
          user={user}
          accessToken={accessToken}
          onBack={() => setCurrentPage("dashboard")}
          onSettings={() => setCurrentPage("settings")}
        />
      )}

      {accessToken && currentPage === "rewards" && (
        <Rewards onBack={() => setCurrentPage("dashboard")} />
      )}

      {accessToken && currentPage === "history" && (
        <History
          onBack={() => setCurrentPage("dashboard")}
          accessToken={accessToken}
        />
      )}

      {accessToken && currentPage === "settings" && (
        <Settings
          onBack={() => setCurrentPage("dashboard")}
          onLogout={handleLogout}
        />
      )}
    </>
  );
}

export default App;
