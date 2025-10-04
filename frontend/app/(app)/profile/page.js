import styles from "./profile.module.css";

const followerStats = [
  { label: "Followers", value: 128 },
  { label: "Following", value: 96 },
  { label: "Groups", value: 8 },
];

const aboutDetails = [
  { label: "Name", value: "Jane Doe" },
  { label: "Nickname", value: "jdoe" },
  { label: "Email", value: "jane@example.com" },
  { label: "Birthday", value: "1996-04-12" },
];

const activityItems = [
  "Accepted a follow request from Lina Marques.",
  "Joined the 'Weekend Hikers' group.",
  "Shared a new post",
];

const posts = [
  {
    id: 1,
    title: "Weekend Picnic",
    summary:
      "Shared a recap of the picnic with a few photos. Waiting on comments from friends.",
    visibility: "Followers",
  },
  {
    id: 2,
    title: "New Group Event",
    summary:
      "Announced a study session for the book club this coming Friday.",
    visibility: "Selected followers",
  },
];

export default function ProfilePage() {
  return (
    <div className={styles.page}>
      <aside className={styles.sidebar}>
        <section className={styles.card}>
          <div className={styles.profileHeader}>
            {/* logic to get the initials from name */}
            <div className={styles.avatarPlaceholder}>JD</div>
            <div className={styles.profileHeaderContent}>
              <h1>Jane Doe</h1>
              <span>Nickname: jdoe</span>
              <div className={styles.statsRow}>
                {followerStats.map((stat) => (
                  <div key={stat.label}>
                    <strong>{stat.value}</strong> {stat.label}
                  </div>
                ))}
              </div>
            </div>
          </div>
          <div className={styles.sectionTitle}>
            <h2>Privacy</h2>
            <button className={styles.buttonGhost} type="button" disabled>
              Toggle profile visibility
            </button>
          </div>
          <small>Privacy controls will connect to the backend session later, whihc there will be a check if session user = profile page then allow edit prvelege.</small>
        </section>

        <section className={styles.card}>
          <div className={styles.sectionTitle}>
            <h2>About</h2>
            <button className={styles.buttonGhost} type="button" disabled>
              Edit
            </button>
          </div>
          <div className={styles.detailList}>
            {aboutDetails.map((detail) => (
              <div key={detail.label} className={styles.detailItem}>
                <span>{detail.label}</span>
                <strong>{detail.value}</strong>
              </div>
            ))}
          </div>
        </section>
      </aside>

      <main className={styles.mainColumn}>
        <section className={styles.card}>
          <div className={styles.sectionTitle}>
            <h2>Recent Activity</h2>
            <button className={styles.buttonGhost} type="button" disabled>
              View all
            </button>
          </div>
          <div className={styles.activityList}>
            {activityItems.map((item, index) => (
              <div key={index} className={styles.activityItem}>
                {item}
              </div>
            ))}
          </div>
        </section>

        <section className={styles.card}>
          <div className={styles.sectionTitle}>
            <h2>Posts</h2>
            <button className={styles.buttonPrimary} type="button" disabled>
              New post
            </button>
          </div>
          <div className={styles.postsList}>
            {posts.map((post) => (
              <article key={post.id} className={styles.postCard}>
                <header>
                  <h3>{post.title}</h3>
                  <small>Visibility: {post.visibility}</small>
                </header>
                <p>{post.summary}</p>
                <button className={styles.buttonGhost} type="button" disabled>
                  Open post
                </button>
              </article>
            ))}
          </div>
        </section>
      </main>
    </div>
  );
}
