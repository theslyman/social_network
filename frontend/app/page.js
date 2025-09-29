import Link from "next/link";

export default function Home() {
  return (
    <main>
      <h1>Social Network</h1>
      <p>We'll build this step by step.</p>
      <p>
        <Link href="/login">Go to login</Link>
      </p>
    </main>
  );
}

