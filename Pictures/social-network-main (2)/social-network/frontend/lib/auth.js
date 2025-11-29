const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function loginUser(credentials) {
  const response = await fetch(`${API_BASE_URL}/api/login`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify(credentials),
  });

  if (!response.ok) {
    const bodyText = await response.text().catch(() => "");
    let message = "Login failed";
    if (bodyText) {
      try {
        const data = JSON.parse(bodyText);
        if (typeof data?.error === "string") {
          message = data.error;
        } else if (typeof data?.message === "string") {
          message = data.message;
        } else {
          message = bodyText;
        }
      } catch {
        message = bodyText;
      }
    }
    throw new Error(message);
  }

  return response.json();
}

export async function registerUser(payload) {
  const response = await fetch(`${API_BASE_URL}/api/register`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });

  if (!response.ok) {
    const bodyText = await response.text().catch(() => "");
    let message = "Registration failed";
    if (bodyText) {
      try {
        const data = JSON.parse(bodyText);
        if (typeof data?.error === "string") {
          message = data.error;
        } else if (typeof data?.message === "string") {
          message = data.message;
        } else {
          message = bodyText;
        }
      } catch {
        message = bodyText;
      }
    }
    throw new Error(message);
  }

  return response.json();
}

export async function logoutUser() {
  const response = await fetch(`${API_BASE_URL}/api/logout`, {
    method: "POST",
    credentials: "include",
  });

  if (!response.ok) {
    const bodyText = await response.text().catch(() => "");
    let message = "Logout failed";
    if (bodyText) {
      message = bodyText;
    }
    throw new Error(message);
  }
}

export async function fetchCurrentUser() {
  const response = await fetch(`${API_BASE_URL}/api/me`, {
    method: "GET",
    credentials: "include",
  });

  if (!response.ok) {
    throw new Error("Not authenticated");
  }

  return response.json();
}
