import { useState, useEffect, useRef } from "react";
import styles from "./profile.module.css";
import UserService from "@/services/UserService";
import { store } from "@/App";
import type { IUser } from "@/models/response/IUser";
import { useNavigate } from "react-router-dom";
import $api from "@/http";

export const getAvatarUrl = (path?: string, seed: string = "user") => {
  if (!path) return `https://api.dicebear.com/7.x/identicon/svg?seed=${seed}`;
  if (path.startsWith("http")) return path;
  const baseUrl = import.meta.env.VITE_API_URL || "http://localhost:8040";
  return `${baseUrl}${path}`;
};

export default function Profile() {
  const [user, setUser] = useState<IUser | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const navigate = useNavigate();

  const loadProfile = async () => {
    try {
      const res = await UserService.fetchUser();
      setUser(res.data);
    } catch (error) {
      console.log("Error loading profile");
    }
  };

  useEffect(() => {
    loadProfile();
  }, []);

  const handleAvatarClick = () => {
    fileInputRef.current?.click();
  };

  const handleAvatarChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const formData = new FormData();
    formData.append("avatar", file);

    try {
      await $api.post("/user/avatar", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      });
      loadProfile();
    } catch (error) {
      console.error("Error uploading avatar:", error);
    }
  };

  const handleLogout = async () => {
    store.logout();
    navigate("/");
  };

  if (!user?.data)
    return (
      <div className={styles.loadingContainer}>
        <div className={styles.spinner}></div>
      </div>
    );

  return (
    <div className={styles.profile}>
      <div className={styles.profileContainer}>
        <div className={styles.leftColumn}>
          <div className={`${styles.avatarCard} cyber-chamfer`}>
            <div className={styles.avatarWrapper} onClick={handleAvatarClick}>
              <img
                src={getAvatarUrl(user.data.avatar_path, user.data.nickname)}
                alt={user.data.nickname}
                className={styles.avatar}
              />
              <div className={styles.avatarOverlay}>
                <span>Изменить</span>
              </div>
            </div>
            <input
              type="file"
              ref={fileInputRef}
              onChange={handleAvatarChange}
              style={{ display: "none" }}
              accept="image/*"
            />
            <h2 className={styles.nickname}>{user.data.nickname}</h2>
            <span className={styles.roleTag}>
              {user.data.is_admin ? "Администратор" : "Участник"}
            </span>

            <div className={styles.statsContainer}>
              <div className={styles.statItem}>
                <span className={styles.statVal}>{user.data.xp}</span>
                <span className={styles.statLabel}>XP</span>
              </div>
              <div className={styles.statItem}>
                <span className={styles.statVal}>{user.data.task_complete}</span>
                <span className={styles.statLabel}>Тасков</span>
              </div>
            </div>
          </div>
        </div>

        <div className={styles.rightColumn}>
          <div className={styles.infoCard}>
            <div className={styles.cardHeader}>
              <h3>Личная информация</h3>
            </div>

            <div className={styles.infoGrid}>
              <div className={styles.infoItem}>
                <div>
                  <label>ФИО</label>
                  <p className={styles.infoValue}>
                    {[
                      user.data.lastname,
                      user.data.firstname,
                      user.data.secondname,
                    ].join(" ")}
                  </p>
                </div>
              </div>

              <div className={styles.infoItem}>
                <div>
                  <label>Почта</label>
                  <p className={styles.infoValue}>{user.data.email}</p>
                </div>
              </div>

              <div className={styles.infoItem}>
                <div>
                  <label>ВУЗ</label>
                  <p className={styles.infoValue}>
                    {user.data.organization || "Не указано"}
                  </p>
                </div>
              </div>

              <div className={styles.infoItem}>
                <div>
                  <label>Контакт</label>
                  <p className={styles.infoValue}>{user.data.contact}</p>
                </div>
              </div>
            </div>

            <div className={styles.actions}>
              <button onClick={handleLogout} className={styles.logoutButton}>
                Выйти из профиля
              </button>
            </div>
          </div>

          <div className={styles.aboutCard}>
            <h3>О себе</h3>
            <p className={styles.aboutText}>{user.data.bio || "Участник еще не рассказал о себе."}</p>
          </div>
        </div>
      </div>
    </div>
  );
}
