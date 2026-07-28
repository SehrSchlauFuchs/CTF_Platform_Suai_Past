import { useState, useEffect } from "react";
import { getUsers } from "@/api";
import type { UserListItem } from "@/api";
import styles from "./users.module.css";
import { getAvatarUrl } from "@/pages/profile/profile";
import $api from "@/http";

export default function Users() {
  const [users, setUsers] = useState<UserListItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [search, setSearch] = useState("");
  const [sortBy, setSortBy] = useState<"xp" | "achievements">("xp");

  // Detailed Modal states
  const [selectedUser, setSelectedUser] = useState<UserListItem | null>(null);
  const [achievements, setAchievements] = useState<any[]>([]);
  const [loadingAchievements, setLoadingAchievements] = useState(false);

  useEffect(() => {
    loadUsers();
  }, [sortBy, search]);

  useEffect(() => {
    if (selectedUser) {
      loadUserAchievements(selectedUser.id);
    } else {
      setAchievements([]);
    }
  }, [selectedUser]);

  const loadUsers = async () => {
    try {
      setLoading(true);
      const data = await getUsers(sortBy, search);
      setUsers(data);
    } catch (err) {
      console.error("Error loading users scoreboard:", err);
    } finally {
      setLoading(false);
    }
  };

  const loadUserAchievements = async (userId: number) => {
    try {
      setLoadingAchievements(true);
      const res = await $api.get(`/achievements/user/${userId}`);
      setAchievements(res.data || []);
    } catch (err) {
      console.error("Error loading user achievements:", err);
      setAchievements([]);
    } finally {
      setLoadingAchievements(false);
    }
  };

  const getRankClass = (index: number) => {
    if (index === 0) return `${styles.rank} ${styles.rank1}`;
    if (index === 1) return `${styles.rank} ${styles.rank2}`;
    if (index === 2) return `${styles.rank} ${styles.rank3}`;
    return styles.rank;
  };

  const getRarityClass = (rarity: string) => {
    switch (rarity?.toUpperCase()) {
      case "COMMON":
        return styles.rarityCommon;
      case "RARE":
        return styles.rarityRare;
      case "EPIC":
        return styles.rarityEpic;
      case "LEGENDARY":
        return styles.rarityLegendary;
      default:
        return "";
    }
  };

  const getRarityLabel = (rarity: string) => {
    switch (rarity?.toUpperCase()) {
      case "COMMON":
        return "Обычная";
      case "RARE":
        return "Редкая";
      case "EPIC":
        return "Эпическая";
      case "LEGENDARY":
        return "Легендарная";
      default:
        return rarity;
    }
  };

  return (
    <div className={styles.usersPage}>
      <header className={styles.usersHeader}>
        <h1 className={`${styles.title} cyber-glitch`}>Участники</h1>
        <p className={styles.subtitle}>
          Глобальный рейтинг участников платформы SUAI-CTF
        </p>
      </header>

      <div className={styles.controls}>
        <div className={styles.searchWrapper}>
          <input
            type="text"
            className={`${styles.searchInput} cyber-chamfer-sm`}
            placeholder="Поиск по никнейму или имени..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>

        <div className={styles.sortGroup}>
          <span className={styles.sortLabel}>Сортировка:</span>
          <div className={styles.sortButtons}>
            <button
              onClick={() => setSortBy("xp")}
              className={`${styles.sortBtn} ${
                sortBy === "xp" ? styles.sortBtnActive : ""
              }`}
            >
              По XP
            </button>
            <button
              onClick={() => setSortBy("achievements")}
              className={`${styles.sortBtn} ${
                sortBy === "achievements" ? styles.sortBtnActive : ""
              }`}
            >
              По ачивкам
            </button>
          </div>
        </div>
      </div>

      {loading ? (
        <div className={styles.loading}>Загрузка рейтинга участников...</div>
      ) : (
        <div className={styles.listContainer}>
          <div className={styles.tableHeader}>
            <span>Ранг</span>
            <span>Пользователь</span>
            <span>XP Очки</span>
            <span>Участия</span>
            <span>Решено задач</span>
          </div>

          {users.map((user, idx) => (
            <div
              key={user.id}
              className={styles.userRow}
              onClick={() => setSelectedUser(user)}
            >
              <div className={getRankClass(idx)}>#{idx + 1}</div>
              <div className={styles.userInfo}>
                <img
                  src={getAvatarUrl(user.avatar_path, user.nickname)}
                  alt={user.nickname}
                  className={styles.avatar}
                />
                <div className={styles.nameGroup}>
                  <span className={styles.nickname}>{user.nickname}</span>
                  <span className={styles.realName}>
                    {user.firstname} {user.lastname}
                  </span>
                </div>
              </div>
              <div className={styles.xpValue}>{user.xp} XP</div>
              <div className={styles.statValue}>{user.ctf_compete} соревн.</div>
              <div className={styles.statValue}>{user.task_complete} задач</div>
            </div>
          ))}

          {users.length === 0 && (
            <div className={styles.emptyState}>Участники не найдены</div>
          )}
        </div>
      )}

      {/* Participant Detail Modal */}
      {selectedUser && (
        <div className={styles.overlay} onClick={() => setSelectedUser(null)}>
          <div
            className={`${styles.modalContainer} cyber-chamfer`}
            onClick={(e) => e.stopPropagation()}
          >
            <button
              className={styles.closeBtn}
              onClick={() => setSelectedUser(null)}
            >
              &times;
            </button>

            <div className={styles.scrollContent}>
              <div className={styles.modalGrid}>
                <div className={styles.modalLeft}>
                  <img
                    src={getAvatarUrl(
                      selectedUser.avatar_path,
                      selectedUser.nickname
                    )}
                    alt={selectedUser.nickname}
                    className={styles.modalAvatar}
                  />
                  <h2 className={styles.modalNickname}>
                    {selectedUser.nickname}
                  </h2>

                  <div className={styles.modalStats}>
                    <div className={styles.modalStat}>
                      <span className={styles.modalStatVal}>
                        {selectedUser.xp}
                      </span>
                      <span className={styles.modalStatLabel}>XP</span>
                    </div>
                    <div className={styles.modalStat}>
                      <span className={styles.modalStatVal}>
                        {selectedUser.task_complete}
                      </span>
                      <span className={styles.modalStatLabel}>Тасков</span>
                    </div>
                  </div>
                </div>

                <div className={styles.modalRight}>
                  <div>
                    <h3 className={styles.modalFullname}>
                      {selectedUser.firstname} {selectedUser.lastname}
                    </h3>
                  </div>

                  <div>
                    <h4 className={styles.modalBioTitle}>О себе</h4>
                    <p className={styles.modalBio}>
                      {selectedUser.bio || "Участник еще не рассказал о себе."}
                    </p>
                  </div>

                  <div>
                    <h4 className={styles.achievementsTitle}>Достижения</h4>
                    {loadingAchievements ? (
                      <p className={styles.modalBio}>Загрузка достижений...</p>
                    ) : achievements.length > 0 ? (
                      <div className={styles.achievementsList}>
                        {achievements.map((ach) => (
                          <div
                            key={ach.id}
                            className={`${styles.achievementItem} cyber-chamfer-sm`}
                          >
                            <div>
                              <span className={styles.achName}>
                                {ach.achievement.name}
                              </span>
                              <span className={styles.achDesc}>
                                {ach.achievement.description}
                              </span>
                            </div>
                            <span
                              className={`${
                                styles.achRarity
                              } ${getRarityClass(ach.achievement.rarity)}`}
                            >
                              {getRarityLabel(ach.achievement.rarity)}
                            </span>
                          </div>
                        ))}
                      </div>
                    ) : (
                      <p className={styles.modalBio}>Достижения отсутствуют.</p>
                    )}
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
