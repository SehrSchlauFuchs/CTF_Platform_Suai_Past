import styles from "./team.module.css";

export default function Team() {
  return (
    <div className={styles.teamPage}>
      <header className={styles.header}>
        <h1 className={`${styles.title} cyber-glitch`}>Команда</h1>
        <p className={styles.subtitle}>Панель управления вашей CTF командой</p>
      </header>

      <div className={styles.card}>
        <span className={styles.icon}>🤝</span>
        <h2 className={styles.cardTitle}>Раздел Команды в разработке</h2>
        <p className={styles.desc}>
          В скором времени здесь появится удобный хаб для командной работы и совместного решения вызовов.
        </p>

        <div className={styles.featuresGrid}>
          <div className={styles.feat}>
            <span className={styles.featTitle}>📋 Состав команды</span>
            <span className={styles.featDesc}>
              Управление списком участников, назначение ролей и просмотр личной статистики каждого тиммейта.
            </span>
          </div>

          <div className={styles.feat}>
            <span className={styles.featTitle}>🔑 Инвайты по коду</span>
            <span className={styles.featDesc}>
              Быстрое приглашение новых игроков через генерацию уникальных одноразовых или постоянных ссылок-инвайтов.
            </span>
          </div>

          <div className={styles.feat}>
            <span className={styles.featTitle}>📊 Командный скорборд</span>
            <span className={styles.featDesc}>
              Детальная аналитика прогресса команды на турнирах, графики решения тасков и сравнение с конкурентами.
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
