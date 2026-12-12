import { useEffect, useRef, useState } from "react";
import { Html5Qrcode } from "html5-qrcode";

function ScanPay({ onBack, onUPIScanned }) {
  const [scannedUPIID, setScannedUPIID] = useState("");
  const [error, setError] = useState("");
  const [scannerError, setScannerError] = useState("");
  const [stoppingCamera, setStoppingCamera] = useState(false);

  const scanHandledRef = useRef(false);

  function extractUPIID(decodedText) {
    const value = decodedText.trim();

    if (value.toLowerCase().startsWith("upi://")) {
      try {
        const parsedURL = new URL(value);
        return (parsedURL.searchParams.get("pa") || "").trim();
      } catch {
        return "";
      }
    }

    return value;
  }

  useEffect(() => {
    let cancelled = false;
    let startTimer = null;
    let startPromise = null;
    let stopPromise = null;

    const scanner = new Html5Qrcode("justpay-qr-reader");

    // Stop the camera and clear the scanner.
    const stopCamera = () => {
      if (stopPromise) {
        return stopPromise;
      }

      stopPromise = (async () => {
        // Wait until camera initialization finishes.
        if (startPromise) {
          try {
            await startPromise;
          } catch {
            // Camera startup may have failed.
          }
        }

        // Explicitly stop the video stream.
        if (scanner.isScanning) {
          await scanner.stop();
        }

        // Clear the scanner only after stopping the camera.
        try {
          scanner.clear();
        } catch (err) {
          console.warn("Scanner cleanup:", err);
        }
      })();

      return stopPromise;
    };

    // Called when a QR code is successfully decoded.
    const handleSuccessfulScan = async (decodedText) => {
      if (cancelled || scanHandledRef.current) {
        return;
      }

      const upiID = extractUPIID(decodedText);

      if (!upiID || !/^[^@\s]+@[^@\s]+$/.test(upiID)) {
        if (!cancelled) {
          setError("This QR code does not contain a valid UPI ID.");
        }
        return;
      }

      // Prevent multiple successful scan callbacks.
      scanHandledRef.current = true;

      setError("");
      setStoppingCamera(true);

      try {
        // Camera must stop before displaying the result.
        await stopCamera();

        if (!cancelled) {
          setScannedUPIID(upiID);
        }
      } catch (err) {
        console.error("Camera stopping failed:", err);

        if (!cancelled) {
          setScannerError(
            "Unable to stop the camera. Please reopen the scanner.",
          );
        }
      } finally {
        if (!cancelled) {
          setStoppingCamera(false);
        }
      }
    };

    // Start the camera.
    const startCamera = async () => {
      if (cancelled) return;

      try {
        startPromise = scanner.start(
          { facingMode: "environment" },
          {
            fps: 10,
            qrbox: {
              width: 250,
              height: 250,
            },
            aspectRatio: 4 / 3,
          },
          handleSuccessfulScan,
          () => {
            // Normal unsuccessful scan frames are ignored.
          },
        );

        await startPromise;

        // If the component was closed during startup,
        // immediately stop the camera.
        if (cancelled) {
          await stopCamera();
        }
      } catch (err) {
        console.error("QR scanner error:", err);

        if (!cancelled) {
          setScannerError(
            "Unable to start the camera. Please check camera permissions.",
          );
        }

        try {
          scanner.clear();
        } catch {
          // Nothing else to clear.
        }
      }
    };

    /*
      Small startup delay is intentional.

      React Strict Mode performs an additional setup/cleanup
      cycle in development. This allows the first setup to be
      cancelled before it initializes the camera.
    */
    startTimer = window.setTimeout(() => {
      startCamera();
    }, 150);

    // Cleanup whenever the user leaves this component.
    return () => {
      cancelled = true;

      if (startTimer !== null) {
        window.clearTimeout(startTimer);
      }

      stopCamera().catch((err) => {
        console.error("Camera cleanup failed:", err);
      });
    };
  }, []);

  // Continue to existing Send Money component.
  function handleContinue() {
    if (!scannedUPIID) {
      setError("Please scan a valid UPI ID first.");
      return;
    }

    onUPIScanned(scannedUPIID);
  }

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

      {/* Scanner content */}
      <main className="max-w-xl mx-auto px-5 py-12">
        <div className="text-center mb-8">
          <h2 className="text-3xl font-bold">Scan & Pay</h2>

          <p className="text-gray-500 mt-2">
            Scan another Just Pay user's QR code.
          </p>
        </div>

        <div className="bg-white rounded-3xl shadow-sm p-6">
          {/* Camera preview */}
          {!scannedUPIID && !scannerError && (
            <>
              <h3 className="font-bold text-lg text-center mb-5">
                Scan Recipient QR Code
              </h3>

              <div
                id="justpay-qr-reader"
                className="w-full max-w-md mx-auto overflow-hidden rounded-xl"
              />

              <style>
                {`
                  #justpay-qr-reader {
                    width: 100%;
                  }

                  #justpay-qr-reader video {
                    width: 100% !important;
                    max-height: 360px !important;
                    object-fit: cover !important;
                    border-radius: 12px;
                  }
                `}
              </style>

              <p className="text-center text-gray-400 text-xs mt-5">
                Camera is active. Point it at a Just Pay QR code.
              </p>
            </>
          )}

          {/* Camera stopping message */}
          {stoppingCamera && (
            <div className="text-center py-6">
              <p className="text-gray-500">
                QR detected. Turning off camera...
              </p>
            </div>
          )}

          {/* Scanner error */}
          {scannerError && (
            <div className="text-center py-8">
              <p className="text-red-600">{scannerError}</p>

              <button
                onClick={onBack}
                className="mt-5 bg-[#20BFA9] px-5 py-3 rounded-xl font-semibold"
              >
                Back to Dashboard
              </button>
            </div>
          )}

          {error && (
            <p className="text-red-600 text-sm text-center mt-4">{error}</p>
          )}

          {/* Successful scan */}
          {scannedUPIID && (
            <div className="text-center py-6">
              <div className="w-16 h-16 bg-green-100 text-green-600 rounded-full flex items-center justify-center text-3xl font-bold mx-auto">
                ✓
              </div>

              <h3 className="text-xl font-bold mt-5">QR Code Scanned</h3>

              <p className="text-gray-500 text-sm mt-2">Recipient UPI ID</p>

              <p className="font-bold text-[#20BFA9] text-lg mt-2 break-all">
                {scannedUPIID}
              </p>

              <button
                onClick={handleContinue}
                className="w-full mt-7 bg-[#20BFA9] text-[#142B3B] font-bold p-4 rounded-xl hover:bg-[#D6E86A]"
              >
                Continue to Payment
              </button>
            </div>
          )}

          {/* Cancel */}
          <button
            onClick={onBack}
            className="w-full mt-4 border border-gray-300 p-4 rounded-xl font-semibold"
          >
            Cancel
          </button>
        </div>

        <p className="text-center text-gray-400 text-xs mt-6">
          Just Pay · Simulated Payment System
        </p>
      </main>
    </div>
  );
}

export default ScanPay;
