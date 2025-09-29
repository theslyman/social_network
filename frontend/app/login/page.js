import styles from "./styles.module.css";

export default function LoginPage() {
  return (
    <main className={styles.wrapper}>
      <h1 className={styles.heading}>Login</h1>
      <form className={styles.form}>
        <div className={styles.field}>
          <label htmlFor="email">Email</label>
          <input id="email" name="email" type="email" required />
        </div>
        <div className={styles.field}>
          <label htmlFor="password">Password</label>
          <input id="password" name="password" type="password" required />
        </div>
        <button className={styles.button} type="submit">
          Sign in
        </button>
      </form>
    </main>
  );
}
