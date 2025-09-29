export default function LoginPage() {
  return (
    <main>
      <h1>Login</h1>
      <form>
        <div>
          <label htmlFor="email">Email</label>
          <input id="email" name="email" type="email" required />
        </div>
        <div>
          <label htmlFor="password" name="password" type="password" required>Password</label>
          <input id="password" name="password" type="password" required/>
        </div>
        <button type="submit">Sign in</button>
      </form>
    </main>
  );
}
