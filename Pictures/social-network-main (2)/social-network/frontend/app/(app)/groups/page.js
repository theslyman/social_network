import styles from "./groups.module.css"

const joinedGroups = [
    {
        id: 1,
        name: "Weekend Gang",
        description: "Weekly hangouts with the buddies",
        members: 34,
        role: "Admin",
    },
    {
        id: 2,
        name: "Car Meets",
        description: "Setting up car events/cruises",
        members: 56,
        role: "Member",
    }
]

const exploreGroups = [
    {
        id: 3,
        name: "Cooking Connosseurs",
        description: "Share recipes and cooking tips",
        members: 17
    },
    {
        id: 4,
        name: "Fortnite gang",
        description: "game nights",
        members: 42,
    },
];


const invitations = [
    { id: 4, group: "Fortnite gang", from: "Mohammed"},
];

const pendingRequests = [
    {id: 3, group: "Cooking Connosseurs", status: "Awaiting Approval"},
];

const upcomingEvents = [
    {id: 1, group: "Car Meets", title: "Friday Courtyard", time: "Friday . 7:00 pm"}
]

export default function GroupsPage() {
    // For now, always show joinedGroups; you can add tab switching logic later
    const currentList = joinedGroups;

  return (
    <div className={styles.page}>
      <section className={styles.mainColumn}>
        <div className={styles.header}>
          <div className={styles.headerTop}>
            <div>
              <h1>Groups</h1>
              <p>Manage your existing groups and explore new communities.</p>
            </div>
            <div className={styles.headerActions}>
              <button className={styles.buttonPrimary} type="button" disabled>
                Create group
              </button>
              <button className={styles.buttonGhost} type="button" disabled>
                Invite people
              </button>
            </div>
          </div>
          <input
            className={styles.searchInput}
            type="search"
            placeholder="Search groups…"
            disabled
          />
          <div className={styles.filterTabs}>
            <button className={`${styles.filterButton} ${styles.filterButtonActive}`} type="button">
              Joined
            </button>
            <button className={styles.filterButton} type="button">
              Explore
            </button>
          </div>
        </div>

        <div className={styles.groupGrid}>
          {currentList.map((group) => (
            <article key={group.id} className={styles.groupCard}>
              <header>
                <h2>{group.name}</h2>
                <div className={styles.groupStats}>{group.members} members</div>
                {group.role && <small>Your role: {group.role}</small>}
              </header>
              <p>{group.description}</p>
              <div className={styles.headerActions}>
                <button className={styles.buttonPrimary} type="button" disabled>
                  Open group
                </button>
                <button className={styles.buttonGhost} type="button" disabled>
                  Manage
                </button>
              </div>
            </article>
          ))}
        </div>
      </section>

      <aside className={styles.sidebar}>
        <section className={styles.widget}>
          <h2>Invitations</h2>
          <div className={styles.widgetList}>
            {invitations.map((invite) => (
              <div key={invite.id} className={styles.widgetItem}>
                <div>
                  <span>{invite.group}</span>
                  <small>Invited by {invite.from}</small>
                </div>
                <button className={styles.buttonPrimary} type="button" disabled>
                  Respond
                </button>
              </div>
            ))}
          </div>
        </section>

        <section className={styles.widget}>
          <h2>Pending Requests</h2>
          <div className={styles.widgetList}>
            {pendingRequests.map((request) => (
              <div key={request.id} className={styles.widgetItem}>
                <div>
                  <span>{request.group}</span>
                  <small>{request.status}</small>
                </div>
                <button className={styles.buttonGhost} type="button" disabled>
                  Cancel
                </button>
              </div>
            ))}
          </div>
        </section>

        <section className={styles.widget}>
          <h2>Upcoming Events</h2>
          <div className={styles.widgetList}>
            {upcomingEvents.map((event) => (
              <div key={event.id} className={styles.widgetItem}>
                <div>
                  <span>{event.title}</span>
                  <small>{event.group} • {event.time}</small>
                </div>
                <button className={styles.buttonGhost} type="button" disabled>
                  View
                </button>
              </div>
            ))}
          </div>
        </section>
      </aside>
    </div>
  );
}