import { Link } from "react-router-dom";
import styles from "./Footer.module.css";

export default function Footer() {
  const currentYear = new Date().getFullYear();

  return (
    <footer className={styles.footer}>
      <div className={styles.footerContainer}>
        <div className={styles.footerBrand}>
          <Link to="/" className={`${styles.footerLogo} cyber-glitch`}>
            SUAI-CTF
          </Link>
          <p className={styles.footerSlogan}>
            Единая образовательная платформа киберполигона ГУАП. Развивай практические навыки ИБ, участвуй в турнирах и соревнуйся с лучшими.
          </p>
        </div>

        <div className={styles.footerLinksGroup}>
          <h4 className={styles.footerLinksTitle}>Навигация</h4>
          <ul className={styles.footerLinksList}>
            <li>
              <Link to="/news" className={styles.footerLink}>
                Новости
              </Link>
            </li>
            <li>
              <Link to="/competitions" className={styles.footerLink}>
                Соревнования
              </Link>
            </li>
            <li>
              <Link to="/users" className={styles.footerLink}>
                Рейтинг участников
              </Link>
            </li>
          </ul>
        </div>

        <div className={styles.footerContact}>
          <h4 className={styles.footerLinksTitle}>Контакты</h4>
          <p className={styles.footerContactInfo}>ГУАП, Санкт-Петербург</p>
          <a href="https://t.me/guap_ru" target="_blank" rel="noopener noreferrer" className={styles.footerLink}>
            Telegram Канал
          </a>
        </div>
      </div>

      <div className={styles.footerBottom}>
        <p className={styles.footerCopy}>
          &copy; {currentYear} SUAI-CTF. Все права защищены.
        </p>
        <span className={styles.footerBuild}>BUILD v1.0.4-BETA</span>
      </div>
    </footer>
  );
}
