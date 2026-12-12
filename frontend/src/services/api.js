const API_BASE_URL = "http://localhost:8080/api/v1";

async function apiRequest(endpoint, options = {}) {
  const response = await fetch(`${API_BASE_URL}${endpoint}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...options.headers,
    },
  });

  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || "Something went wrong");
  }

  return data;
}

export function registerUser(userData) {
  return apiRequest("/auth/register", {
    method: "POST",
    body: JSON.stringify({
      full_name: userData.fullName,
      email: userData.email,
      phone: userData.phone,
      password: userData.password,
    }),
  });
}

export function loginUser(credentials) {
  return apiRequest("/auth/login", {
    method: "POST",
    body: JSON.stringify({
      identifier: credentials.identifier,
      password: credentials.password,
    }),
  });
}

export function getAccountBalance(token) {
  return apiRequest("/accounts/balance", {
    method: "GET",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });
}

export function resolveUPIID(token, upiID) {
  return apiRequest(`/accounts/resolve/${encodeURIComponent(upiID)}`, {
    method: "GET",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });
}

export function getCurrentUser(token) {
  return apiRequest("/users/me", {
    method: "GET",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });
}

export function topUpWallet(token, amountPaise, idempotencyKey) {
  return apiRequest("/payments/top-up", {
    method: "POST",
    headers: {
      Authorization: `Bearer ${token}`,
      "Idempotency-Key": idempotencyKey,
    },
    body: JSON.stringify({
      amount_paise: amountPaise,
    }),
  });
}

export function sendPayment(token, paymentData, idempotencyKey) {
  return apiRequest("/payments/send", {
    method: "POST",
    headers: {
      Authorization: `Bearer ${token}`,
      "Idempotency-Key": idempotencyKey,
    },
    body: JSON.stringify({
      receiver_upi_id: paymentData.receiverUPIID,
      amount_paise: paymentData.amountPaise,
      description: paymentData.description,
    }),
  });
}

// export function getPaymentHistory(token) {
//   return apiRequest("/payments/history", {
//     method: "GET",
//     headers: {
//       Authorization: `Bearer ${token}`,
//     },
//   });
// }

export function getPaymentHistory(
  token,
  limit = 20,
  offset = 0,
  fromDate = "",
  toDate = "",
) {
  const params = new URLSearchParams();

  params.set("limit", String(limit));
  params.set("offset", String(offset));

  if (fromDate && toDate) {
    params.set("from_date", fromDate);
    params.set("to_date", toDate);
  }

  const endpoint = `/payments/history?${params.toString()}`;

  console.log("Payment history request:", endpoint);

  return apiRequest(endpoint, {
    method: "GET",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });
}
export function requestPasswordReset(email) {
  return apiRequest("/auth/forgot-password", {
    method: "POST",
    body: JSON.stringify({ email }),
  });
}

export function verifyResetOTP(email, otp) {
  return apiRequest("/auth/verify-reset-otp", {
    method: "POST",
    body: JSON.stringify({ email, otp }),
  });
}
export function verifyRegistrationOTP(email, otp) {
  return apiRequest("/auth/verify-registration-otp", {
    method: "POST",
    body: JSON.stringify({ email, otp }),
  });
}

export function resetPassword(email, otp, newPassword) {
  return apiRequest("/auth/reset-password", {
    method: "POST",
    body: JSON.stringify({
      email,
      otp,
      new_password: newPassword,
    }),
  });
}

export function getMyAccount(token) {
  return apiRequest("/accounts/me", {
    method: "GET",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  });
}
