import { useContext } from "react";
import { Link } from "react-router-dom";
import { Context } from "../App";
import { observer } from "mobx-react-lite";
import styles from "./index.module.css";

function Home() {
  const { store } = useContext(Context);

  return (
    <div className={styles.homePage}>
      {/* Hero Section */}
      <section className={styles.hero}>
        <h1 className={`${styles.title} cyber-glitch`}>SUAI-CTF</h1>
        <h2 className={styles.subtitle}>
          Единая образовательная платформа киберполигона ГУАП
        </h2>
        <p className={styles.description}>
          Инновационная среда для обучения, соревнований и развития навыков в области защиты информации. Управляй командами, проходи испытания и отслеживай свой прогресс в реальном времени.
        </p>

        <div className={styles.ctaGroup}>
          {store.isAuth ? (
            <Link to="/competitions" className={styles.primaryBtn}>
              В бой (Соревнования)
            </Link>
          ) : (
            <>
              <Link to="/register" className={styles.primaryBtn}>
                Зарегистрироваться
              </Link>
              <Link to="/login" className={styles.secondaryBtn}>
                Войти в систему
              </Link>
            </>
          )}
        </div>
      </section>

      {/* Stats Section */}
      <section className={styles.statsSection}>
        <h3 className={styles.sectionTitle}>Платформа в цифрах</h3>
        <div className={styles.statsGrid}>
          <div className={styles.statCard}>
            <span className={styles.statValue}>150+</span>
            <span className={styles.statLabel}>Активных участников</span>
          </div>
          <div className={styles.statCard}>
            <span className={styles.statValue}>12+</span>
            <span className={styles.statLabel}>Вузов и организаций</span>
          </div>
          <div className={styles.statCard}>
            <span className={styles.statValue}>8+</span>
            <span className={styles.statLabel}>Созданных команд</span>
          </div>
          <div className={styles.statCard}>
            <span className={styles.statValue}>300+</span>
            <span className={styles.statLabel}>Решенных тасков</span>
          </div>
        </div>
      </section>

      {/* Features Section */}
      <section className={styles.statsSection}>
        <h3 className={styles.sectionTitle}>Наши особенности</h3>
        <div className={styles.featuresGrid}>
          <div className={styles.featureCard}>
            <span className={styles.featureIcon}>🕹️</span>
            <h4 className={styles.featureTitle}>Динамический CTFd</h4>
            <p className={styles.featureDesc}>
              Автоматическое развертывание индивидуальных инстансов соревнований через Docker SDK и интеллектуальную маршрутизацию Traefik.
            </p>
          </div>
          <div className={styles.featureCard}>
            <span className={styles.featureIcon}>🤝</span>
            <h4 className={styles.featureTitle}>Командный центр</h4>
            <p className={styles.featureDesc}>
              Создавай команды, приглашай участников по уникальным кодам и управляйте совместным участием в турнирах.
            </p>
          </div>
          <div className={styles.featureCard}>
            <span className={styles.featureIcon}>🏆</span>
            <h4 className={styles.featureTitle}>Система достижений</h4>
            <p className={styles.featureDesc}>
              Получай XP за решение задач и участие в состязаниях, открывая уникальные цифровые награды и ачивки в профиле.
            </p>
          </div>
        </div>
      </section>
    </div>
  );
}

export default observer(Home);

