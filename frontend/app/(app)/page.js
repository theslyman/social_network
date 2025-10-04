import Link from "next/link";
import styles from "./home.module.css";

const placeholderPosts = [
  {
    id: 1,
    author: "Jane Doe",
    audience: "Followers",
    time: "2h ago",
    body:
      "Prototype post describing how a user update will appear. Once the backend is wired, this card will pull text, media, and reactions from the API.",
  },
  {
    id: 2,
    author: "Study Group",
    audience: "Group",
    time: "Yesterday",
    body:
      "Group posts will land here too. We can surface attachments, polls, or event reminders depending on the post type.",
  },
];

const suggestedPeople = [
  //lets do top 3 last registered people on the app
  { id: 1, name: "Hassan Abbas", sharedGroups: 3 },
  { id: 2, name: "Ahmed Haider", sharedGroups: 1 },
  { id: 3, name: "Khadija", sharedGroups: 2},
];


const followRequests = [
  { id: 1, name: "Lina Marques", mutuals: 2 },
  { id: 2, name: "James Lee", mutuals: 0 },
];


export default function Home() {
  return (
    <div className={styles.layout}>
      <section className={styles.feedColumn}>
        <article className={styles.composer}>
          <div>
            <h1>Share an update</h1>
            <p>Stories, photos, and GIFs will appear in your followers' feeds.</p>
          </div>
          <textarea
            placeholder="What's on your mind? (Composer will connect to the backend soon.)"
            disabled
          />
          <div className={styles.composerFooter}>
            <small>Privacy controls and media uploads will be added during the API phase.</small>
            <div className={styles.buttonGroup}>
              <button className={styles.buttonGhost} type="button" disabled>
                Add media
              </button>
              <button className={styles.buttonPrimary} type="button" disabled>
                Post
              </button>
            </div>
          </div>
        </article>

        <div className={styles.feedList}>
          {placeholderPosts.map((post) => (
            <article key={post.id} className={styles.postCard}>
              <div className={styles.postMeta}>
                <strong>{post.author}</strong>
                                <span>- {post.time}</span>
                                <span>- {post.audience}</span>
              </div>
              <p className={styles.postBody}>{post.body}</p>
              <div className={styles.postActions}>
                <span>Like</span>
                <span>Comment</span>
                <span>Share</span>
              </div>
            </article>
          ))}
        </div>
      </section>

      <aside className={styles.sidebar}>

        <section className={styles.widget}>
          <h2>Follow Requests</h2>
          <div className={styles.widgetList}>
            {followRequests.map((request) => (
              <div key={request.id} className={styles.widgetItem}>
                <span>{request.name}</span>
                <Link href="/notifications">Review</Link>
              </div>
            ))}
          </div>
          <small>Manage approvals inside notifications and can view the page</small>
        </section>

                <section className={styles.widget}>
          <h2>People You May Know</h2>
          <div className={styles.widgetList}>
            {suggestedPeople.map((person) => (
              <div key={person.id} className={styles.widgetItem}>
                <span>{person.name}</span>
                <Link href="/profile">View</Link>
              </div>
            ))}
          </div>
          <small>we can do top 3 most recent registered users</small>
        </section>

        
      </aside>
    </div>
  );
}
