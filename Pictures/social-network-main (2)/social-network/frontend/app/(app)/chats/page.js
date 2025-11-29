import styles from "./chats.module.css";

const conversations = [
  { id: 1, name: "Lina Marques", lastMessage: "See you tomorrow!", time: "2m" },
  { id: 2, name: "Weekend Hikers", lastMessage: "Trail map uploaded.", time: "15m" },
  { id: 3, name: "Book Club", lastMessage: "Reminder: Friday meetup", time: "1h" },
];

const messages = [
  { id: 1, author: "them", text: "Are we still on for the hike this weekend?", time: "10:32" },
  { id: 2, author: "me", text: "Yep! I'll bring snacks and water.", time: "10:34" },
  { id: 3, author: "them", text: "Perfect. I'll share the meeting point soon.", time: "10:35" },
];

export default function ChatsPage() {
  return (
    <div className={styles.page}>
      <aside className={styles.sidebar}>
        <div className={styles.conversationList}>
          {conversations.map((conversation, index) => (
            <button
              key={conversation.id}
              type="button"
              className={`${styles.conversationItem} ${index === 0 ? styles.conversationItemActive : ""}`}
              disabled
            >
              <strong>{conversation.name}</strong>
              <div>{conversation.lastMessage}</div>
              <small>{conversation.time}</small>
            </button>
          ))}
        </div>
      </aside>

      <section className={styles.mainColumn}>
        <header className={styles.chatHeader}>
          <h1>Lina Marques</h1>
          <p>Messages are private between you and followers you approve.</p>
        </header>

        <div className={styles.messagesPanel}>
          {messages.map((message) => (
            <div
              key={message.id}
              className={`${styles.messageBubble} ${message.author === "me" ? styles.messageBubbleAuthor : ""}`}
            >
              <p>{message.text}</p>
              <small>{message.time}</small>
            </div>
          ))}
        </div>

        <form className={styles.composer}>
          <textarea
            placeholder="Write a message (real-time chat coming soon)"
            disabled
          />
          <button className={styles.buttonPrimary} type="button" disabled>
            Send
          </button>
        </form>
      </section>
    </div>
  );
}
