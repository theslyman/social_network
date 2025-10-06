import styles from "./notifications.module.css";

const followRequests = [
  { id: 1, name: "Lina Marques", since: "2h ago" },
  { id: 2, name: "Evan Brooks", since: "Yesterday" },
];

const groupInvitations = [
  { id: 1, group: "Weekend Hikers", from: "Thomas Reed" },
];

const joinRequests = [
  { id: 1, group: "Book Club", user: "Priya Sharma", since: "3 days ago" },
];

const groupEvents = [
  { id: 1, group: "Book Club", title: "Mystery Novel Night", time: "Fri - 7:00 PM" },
  { id: 2, group: "Weekend Hikers", title: "Sunrise Trail", time: "Sun - 6:00 AM" },
];

export default function NotificationsPage() {
  return (
    <div className={styles.page}>
      <h1>Notifications Center</h1>

      <section className={styles.card}>
        <header>
          <h2>Follow Requests</h2>
          <small>Accept or decline people who want to follow you.</small>
        </header>
        <div className={styles.list}>
          {followRequests.map((request) => (
            <div key={request.id} className={styles.listItem}>
              <div className={styles.listItemContent}>
                <strong>{request.name}</strong>
                <small>{request.since}</small>
              </div>
              <div className={styles.buttonRow}>
                <button className={styles.buttonPrimary} type="button" disabled>
                  Accept
                </button>
                <button className={styles.buttonGhost} type="button" disabled>
                  Decline
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className={styles.card}>
        <header>
          <h2>Group Invitations</h2>
          <small>Groups inviting you to join.</small>
        </header>
        <div className={styles.list}>
          {groupInvitations.map((invite) => (
            <div key={invite.id} className={styles.listItem}>
              <div className={styles.listItemContent}>
                <strong>{invite.group}</strong>
                <small>Invited by {invite.from}</small>
              </div>
              <div className={styles.buttonRow}>
                <button className={styles.buttonPrimary} type="button" disabled>
                  Respond
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className={styles.card}>
        <header>
          <h2>Join Requests</h2>
          <small>Users waiting on your approval.</small>
        </header>
        <div className={styles.list}>
          {joinRequests.map((request) => (
            <div key={request.id} className={styles.listItem}>
              <div className={styles.listItemContent}>
                <strong>{request.user}</strong>
                <small>{request.group} - {request.since}</small>
              </div>
              <div className={styles.buttonRow}>
                <button className={styles.buttonPrimary} type="button" disabled>
                  Approve
                </button>
                <button className={styles.buttonGhost} type="button" disabled>
                  Decline
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className={styles.card}>
        <header>
          <h2>Group Events</h2>
          <small>Upcoming events created by your groups.</small>
        </header>
        <div className={styles.list}>
          {groupEvents.map((event) => (
            <div key={event.id} className={styles.listItem}>
              <div className={styles.listItemContent}>
                <strong>{event.title}</strong>
                <small>{event.group} - {event.time}</small>
              </div>
              <div className={styles.buttonRow}>
                <button className={styles.buttonGhost} type="button" disabled>
                  View
                </button>
              </div>
            </div>
          ))}
        </div>
      </section>
    </div>
  );
}
