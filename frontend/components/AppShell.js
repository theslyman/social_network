"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import styles from "./AppShell.module.css";

const navItems = [
  { label: "Home", href: "/" },
  { label: "My Profile", href: "/profile" },
  { label: "Groups", href: "/groups" },
  { label: "Notifications", href: "/notifications" },
  { label: "Chats", href: "/chats" },
];

export default function AppShell({ children }) {
  const pathname = usePathname();

  return (
    <div className={styles.appWrapper}>
      <header className={styles.header}>
        <div className={styles.brand}>Social Network (WIP)</div>
        <Link href="/login" className={styles.logoutButton}>
          Log out
        </Link>
      </header>

      <div className={styles.body}>
        <nav className={styles.sidebar}>
          <ul>
            {navItems.map((item) => {
              const isActive =
                item.href ==="/"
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
