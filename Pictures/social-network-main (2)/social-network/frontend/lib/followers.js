const API_BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";

export async function sendFollowRequest(targetUserId) {
  const response = await fetch(`${API_BASE_URL}/api/follow`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({ targetUserId }),
  });

  if (!response.ok) {
    const message = await response.text().catch(() => "Follow failed");
    throw new Error(message || "Follow failed");
  }

  return response.json();
}

export async function respondToFollow(followId, action) {
  const response = await fetch(`${API_BASE_URL}/api/follow/decision`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "include",
    body: JSON.stringify({ followId, action }),
  });

  if (!response.ok) {
    const message = await response.text().catch(() => "Unable to update follow");
    throw new Error(message || "Unable to update follow");
  }

  return response.json();
}
