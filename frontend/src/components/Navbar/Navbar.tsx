import { Link, useLocation } from "react-router-dom";
import styles from "./Navbar.module.css";

import { useContext, useState, useEffect } from "react";
import { Context } from "@/App";
import { observer } from "mobx-react-lite";

import {
  NewsIcon,
  CompetitionsIcon,
  TeamIcon,
  AdminIcon,
  ProfileIcon,
  LoginIcon,
  RegisterIcon,
} from "@/assets/icons/Navbar";

const UsersIcon = () => (
  <svg
    width="14"
    height="14"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth="2.5"
    strokeLinecap="round"
    strokeLinejoin="round"
    style={{ fill: "none", stroke: "currentColor", width: "12px", height: "12px" }}
  >
    <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
    <circle cx="9" cy="7" r="4" />
    <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
    <path d="M16 3.13a4 4 0 0 1 0 7.75" />
  </svg>
);

function Navbar() {
  const location = useLocation();
  const { store } = useContext(Context);
  const [activeTab, setActiveTab] = useState<string>("");

  useEffect(() => {
    const path = location.pathname.split("/")[1];
    setActiveTab(path);
  }, [location.pathname]);

  const isAdmin = store.isAuth && store.user?.data?.is_admin;
  const isTeam = store.isAuth;

  return (
    <nav className={styles.navbar}>
      <div className={styles.navbarInner}>
        <Link
          to="/"
          className={`${styles.navbarLogo} cyber-glitch`}
          onClick={() => setActiveTab("news")}
        >
          SUAI-CTF
        </Link>

        <div className={styles.navbarContainer}>
          <Link
            to="/news"
            className={`${styles.userMenu} ${
              activeTab === "news" || activeTab === ""
                ? styles.activeTab
                : styles.nonActiveTab
            }`}
            onClick={() => setActiveTab("news")}
          >
            <NewsIcon />
            <span className={styles.navbarLink}>Новости</span>
          </Link>

          <Link
            to="/competitions"
            className={`${styles.userMenu} ${
              activeTab === "competitions"
                ? styles.activeTab
                : styles.nonActiveTab
            }`}
            onClick={() => setActiveTab("competitions")}
          >
            <CompetitionsIcon />
            <span className={styles.navbarLink}>Соревнования</span>
          </Link>

          <Link
            to="/users"
            className={`${styles.userMenu} ${
              activeTab === "users" ? styles.activeTab : styles.nonActiveTab
            }`}
            onClick={() => setActiveTab("users")}
          >
            <UsersIcon />
            <span className={styles.navbarLink}>Участники</span>
          </Link>

          {isTeam && (
            <Link
              to="/team"
              className={`${styles.userMenu} ${
                activeTab === "team" ? styles.activeTab : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("team")}
            >
              <TeamIcon />
              <span className={styles.navbarLink}>Команда</span>
            </Link>
          )}

          {isAdmin && (
            <Link
              to="/admin"
              className={`${styles.userMenu} ${
                activeTab === "admin" ? styles.activeTab : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("admin")}
            >
              <AdminIcon />
              <span className={styles.navbarLink}>Панель админа</span>
            </Link>
          )}

          {store.isLoading ? (
            <div>Загрузка</div>
          ) : store.isAuth ? (
            <Link
              to="/profile"
              className={`${styles.userMenu} ${
                activeTab === "profile" ? styles.activeTab : styles.nonActiveTab
              }`}
              onClick={() => setActiveTab("profile")}
            >
              <ProfileIcon />
              <span className={styles.navbarLink}>Профиль</span>
            </Link>
          ) : (
            <>
              <Link
                to="/login"
                className={`${styles.userMenu} ${
                  activeTab === "login" ? styles.activeTab : styles.nonActiveTab
                }`}
                onClick={() => setActiveTab("login")}
              >
                <LoginIcon />
                <span className={styles.navbarLink}>Войти</span>
              </Link>

              <Link
                to="/register"
                className={`${styles.userMenu} ${
                  activeTab === "register"
                    ? styles.activeTab
                    : styles.nonActiveTab
                }`}
                onClick={() => setActiveTab("register")}
              >
                <RegisterIcon />
                <span className={styles.navbarLink}>Регистрация</span>
              </Link>
            </>
          )}
        </div>
      </div>
    </nav>
  );
}

export default observer(Navbar);
