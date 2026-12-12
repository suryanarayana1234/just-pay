import { useEffect, useRef, useState } from "react";
import { QRCodeCanvas } from "qrcode.react";
import { getMyAccount } from "../services/api";

function Profile({ user, accessToken, onBack, onSettings }) {
  const [account, setAccount] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const qrRef = useRef(null);

  // Get user information from the authenticated user response.
  const displayName =
    user?.full_name?.trim() ||
    user?.fullName?.trim() ||
    user?.FullName?.trim() ||
    "User";

  const email = user?.email || user?.Email || "Not available";

  const mobile =
    user?.mobile_number || user?.phone_number || user?.phone || "Not provided";

  const avatarInitial = displayName.charAt(0).toUpperCase();

  // Fetch the logged-in user's own account from Go backend.
  useEffect(() => {
    let isMounted = true;

    async function fetchAccount() {
      if (!accessToken) {
        setError("Please log in again.");
        setLoading(false);
        return;
      }

      setLoading(true);
      setError("");

      try {
        const result = await getMyAccount(accessToken);

        if (!result.upi_id) {
          throw new Error("UPI ID was not found.");
        }

        if (isMounted) {
          setAccount(result);
        }
      } catch (err) {
        if (isMounted) {
          setError(err.message || "Unable to load account information.");
        }
      } finally {
        if (isMounted) {
          setLoading(false);
        }
      }
    }

    fetchAccount();

    return () => {
      isMounted = false;
    };
  }, [accessToken]);

  // Download the personal QR code.
  function handleDownloadQR() {
    if (!qrRef.current) {
      return;
    }

    const canvas = qrRef.current;
    const imageURL = canvas.toDataURL("image/png");

    const link = document.createElement("a");
    link.href = imageURL;
    link.download = "justpay-my-qr.png";
    link.click();
  }

  return (
    <div className="min-h-screen bg-[#F7F8F3] text-[#142B3B]">
      {/* Header */}
      <header className="bg-[#142B3B] text-white px-6 py-5">
        <div className="max-w-3xl mx-auto flex items-center gap-4">
          <button onClick={onBack} className="text-2xl hover:text-[#20BFA9]">
            ←
          </button>

          <h1 className="text-xl font-bold">My Profile</h1>
        </div>
      </header>

      <main className="max-w-3xl mx-auto px-5 py-8">
        {/* Profile Card */}
        <section className="bg-white rounded-2xl shadow-sm p-6">
          <div className="flex items-center gap-5">
            <div className="w-16 h-16 rounded-full bg-[#20BFA9] flex items-center justify-center text-2xl font-bold">
              {avatarInitial}
            </div>

            <div>
              <h2 className="text-xl font-bold">{displayName}</h2>

              <p className="text-sm text-gray-500">Just Pay user</p>

              <span className="text-xs text-green-600 font-semibold">
                ● Account Active
              </span>
            </div>
          </div>
        </section>

        {/* Personal Information */}
        <section className="mt-8">
          <h3 className="text-lg font-bold mb-4">Personal Information</h3>

          <div className="bg-white rounded-2xl shadow-sm divide-y divide-gray-100">
            <div className="p-5">
              <p className="text-sm text-gray-500">Full Name</p>

              <p className="font-semibold mt-1">{displayName}</p>
            </div>

            <div className="p-5">
              <p className="text-sm text-gray-500">Email Address</p>

              <p className="font-semibold mt-1 break-all">{email}</p>
            </div>

            <div className="p-5">
              <p className="text-sm text-gray-500">Mobile Number</p>

              <p className="font-semibold mt-1">{mobile}</p>
            </div>

            <div className="p-5">
              <p className="text-sm text-gray-500">UPI ID</p>

              {loading ? (
                <p className="text-gray-400 mt-1">Loading UPI ID...</p>
              ) : error ? (
                <p className="text-red-600 text-sm mt-1">{error}</p>
              ) : (
                <p className="font-semibold text-[#20BFA9] mt-1 break-all">
                  {account.upi_id}
                </p>
              )}
            </div>

            {account?.account_id && (
              <div className="p-5">
                <p className="text-sm text-gray-500">Account ID</p>

                <p className="text-sm font-medium mt-1 break-all">
                  {account.account_id}
                </p>
              </div>
            )}
          </div>
        </section>

        {/* My Personal QR Code */}
        <section className="mt-8">
          <h3 className="text-lg font-bold mb-4">My QR Code</h3>

          <div className="bg-white rounded-2xl shadow-sm p-7 text-center">
            <h4 className="text-xl font-bold">Receive Money</h4>

            <p className="text-sm text-gray-500 mt-2">
              Let other Just Pay users scan your QR code to find your UPI ID.
            </p>

            {loading ? (
              <div className="py-12 text-gray-400">
                Generating your QR code...
              </div>
            ) : error || !account?.upi_id ? (
              <p className="text-red-600 text-sm mt-6">
                QR code cannot be generated because your UPI ID is unavailable.
              </p>
            ) : (
              <>
                <div className="flex justify-center mt-7">
                  <div className="bg-white border border-gray-200 rounded-2xl p-4">
                    <QRCodeCanvas
                      ref={qrRef}
                      value={account.upi_id}
                      size={220}
                      level="H"
                      includeMargin={true}
                    />
                  </div>
                </div>

                <p className="font-bold text-[#142B3B] mt-5 break-all">
                  {account.upi_id}
                </p>

                <p className="text-xs text-gray-400 mt-2">
                  Just Pay Personal Payment QR
                </p>

                <button
                  onClick={handleDownloadQR}
                  className="mt-6 w-full bg-[#20BFA9] text-[#142B3B] py-3 rounded-xl font-semibold hover:bg-[#D6E86A]"
                >
                  Download My QR Code
                </button>
              </>
            )}
          </div>
        </section>

        {/* Account Settings */}
        <section className="mt-8">
          <h3 className="text-lg font-bold mb-4">Account Settings</h3>

          <button
            onClick={onSettings}
            className="w-full bg-white rounded-2xl shadow-sm p-5 flex justify-between items-center hover:shadow-md"
          >
            <div className="text-left">
              <p className="font-semibold">Settings and Security</p>

              <p className="text-sm text-gray-500 mt-1">
                Manage privacy, security and preferences
              </p>
            </div>

            <span className="text-xl">→</span>
          </button>
        </section>

        <p className="text-center text-xs text-gray-400 mt-10">
          Just Pay — Money moves. Life flows.
        </p>
      </main>
    </div>
  );
}

export default Profile;
