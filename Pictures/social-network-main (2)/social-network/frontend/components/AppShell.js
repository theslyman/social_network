"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import styles from "./AppShell.module.css";
import { logoutUser, fetchCurrentUser } from "@/lib/auth";

const navItems = [
  { label: "Home", href: "/" },
  { label: "My Profile", href: "/profile" },
  { label: "Groups", href: "/groups" },
  { label: "Notifications", href: "/notifications" },
  { label: "Chats", href: "/chats" },
];

export default function AppShell({ children }) {
  const pathname = usePathname();
  const router = useRouter();
  const [isLoggingOut, setIsLoggingOut] = useState(false);
  const [isCheckingSession, setIsCheckingSession] = useState(true);
  const [currentUser, setCurrentUser] = useState(null);

  useEffect(() => {
    let cancelled = false;

    async function verifySession() {
      try {
        const user = await fetchCurrentUser();
        if (!cancelled) {
          setCurrentUser(user);
          setIsCheckingSession(false);
        }
      } catch (error) {
        if (!cancelled) {
          setIsCheckingSession(false);
          router.replace("/login");
        }
      }
    }

    verifySession();

    return () => {
      cancelled = true;
    };
  }, [router]);

  async function handleLogout() {
    if (isLoggingOut) {
      return;
    }

    setIsLoggingOut(true);
    try {
      await logoutUser();
      setCurrentUser(null);
      router.push("/login");
    } catch (error) {
      console.error("Failed to log out", error);
      setIsLoggingOut(false);
    }
  }

  if (isCheckingSession) {
    return (
      <div className={styles.loadingState}>
        <p>Checking session…</p>
      </div>
    );
  }

  return (
    <div className={styles.appWrapper}>
      <header className={styles.header}>
        <div className={styles.brand}>Social Network (WIP)</div>
        <button
          type="button"
          className={styles.logoutButton}
          onClick={handleLogout}
          disabled={isLoggingOut}
        >
          {isLoggingOut ? "Logging out..." : "Log out"}
        </button>
      </header>

      <div className={styles.body}>
        <nav className={styles.sidebar}>
          <ul>
            {navItems.map((item) => {
              const isActive =
                item.href === "/"
                  ? pathname === "/"
                  : pathname.startsWith(item.href);
              return (
                <li key={item.href}>
                  <Link
                    href={item.href}
                    className={isActive ? styles.activeNavLink : ""}
                  >
                    {item.label}
                  </Link>
                </li>
              );
            })}
          </ul>
        </nav>

        <main className={styles.main}>{children}</main>
      </div>
    </div>
  );
}
