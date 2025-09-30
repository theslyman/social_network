"use client";

import styles from "./styles.module.css";
import Link from "next/link";

export default function RegisterPage() {
    return (
        <main className={styles.wrapper}>
            <h1 className={styles.heading}>Create Account</h1>
            <form className={styles.form}>
                {/* fields */}
                <div className={styles.field}>
                    <label className={styles.label} htmlFor="firstName">First Name</label>
                    <input id="firstName" name="firstName" type="text" required />
                </div>
                <div className={styles.field}>
                    <label htmlFor="lastName">Last Name</label>
                    <input id="lastName" name="lastName" type="text" required />
                </div>
                <div className={styles.field}>
                    <label htmlFor="email">Email</label>
                    <input id="email" name="email" type="email" required />
                </div>
                <div className={styles.field}>
                    <label htmlFor="password">Password</label>
                    <input id="password" name="password" type="password" required />
                </div>
                <div className={styles.field}>
                    <label htmlFor="dob">Date of Birth</label>
                    <input id="dob" name="dob" type="date" required />
                </div>
                <div className={styles.buttonRow}>
                    <button className={styles.button} type="submit">
                        Sign up
                    </button>
                </div>
                <p className={styles.helperText}>
                    Dont have an account? <Link href="/login">Login</Link>
                </p>
            </form>
        </main>
    )
}