"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import styles from "./AppShell.module.css";

const navItems = [
  { label: "Feed", href: "/feed" },
  { label: "Profile", href: "/profile" },
  { label: "Groups", href: "/groups" },
  { label: "Notifications", href: "/notifications" },
  { label: "Chats", href: "/chats" },
];

export default function AppShell({ children }) {
  const pathname = usePathname();

  return (
    <div className={styles.appWrapper}>
      <header className={styles.header}>
        <div className={styles.brand}>Social Network</div>
        <div className={styles.userPlaceholder}>You (placeholder)</div>
      </header>

      <div className={styles.body}>
        <nav className={styles.sidebar}>
          <ul>
            {navItems.map((item) => {
              const isActive = pathname.startsWith(item.href);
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
