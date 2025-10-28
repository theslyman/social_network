"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useState } from "react";
import styles from "./AppShell.module.css";
import { logoutUser } from "@/lib/auth";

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

  async function handleLogout() {
    if (isLoggingOut) {
      return;
    }

    setIsLoggingOut(true);
    try {
      await logoutUser();
      router.push("/login");
    } catch (error) {
      console.error("Failed to log out", error);
      setIsLoggingOut(false);
    }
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
