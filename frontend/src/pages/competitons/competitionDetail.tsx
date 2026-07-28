import { useState, useEffect, useContext } from "react";
import { useParams, Link } from "react-router-dom";
import styles from "./competitionDetail.module.css";
import {
  getCompetitionDetail,
  getEventTeams,
  createEventTeam,
  joinEventTeam,
} from "@/api";
import type { CompetitionDetailResponse, EventTeamInfo } from "@/api";
import { Context } from "@/App";
import { observer } from "mobx-react-lite";

const getStatusBadge = (status: string) => {
  switch (status?.toUpperCase()) {
    case "PLANNING":
      return { label: "В разработке", className: styles.statusPlanning };
    case "SCHEDULED":
      return { label: "Запланировано", className: styles.statusScheduled };
    case "ACTIVE":
      return { label: "Идет сейчас", className: styles.statusActive };
    case "COMPLETED":
      return { label: "Завершено", className: styles.statusCompleted };
    default:
      return { label: status, className: "" };
  }
};

const CompetitionDetail = observer(() => {
  const { id } = useParams<{ id: string }>();
  const eventId = Number(id);
  const { store } = useContext(Context);

  const [detail, setDetail] = useState<CompetitionDetailResponse | null>(null);
  const [teams, setTeams] = useState<EventTeamInfo[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Forms
  const [newTeamName, setNewTeamName] = useState("");
  const [inviteCode, setInviteCode] = useState("");
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (eventId) {
      loadData();
    }
  }, [eventId]);

  const loadData = async () => {
    try {
      setLoading(true);
      setError(null);
      const [detailData, teamsData] = await Promise.all([
        getCompetitionDetail(eventId),
        getEventTeams(eventId),
      ]);
      setDetail(detailData);
      setTeams(teamsData || []);
    } catch (err: any) {
      console.error(err);
      setError(err?.response?.data?.detail || "Ошибка при загрузке информации о соревновании");
    } finally {
      setLoading(false);
    }
  };

  const handleCreateTeam = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newTeamName.trim()) return;
    setFormError(null);
    try {
      await createEventTeam(eventId, newTeamName);
      setNewTeamName("");
      loadData();
    } catch (err: any) {
      setFormError(err?.response?.data?.detail || "Ошибка создания команды");
    }
  };

  const handleJoinTeam = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inviteCode.trim()) return;
    setFormError(null);
    try {
      await joinEventTeam(eventId, inviteCode);
      setInviteCode("");
      loadData();
    } catch (err: any) {
      setFormError(err?.response?.data?.detail || "Некорректный код приглашения");
    }
  };

  const handleRegisterSolo = async () => {
    setFormError(null);
    try {
      if (store.user?.data?.nickname) {
        await createEventTeam(eventId, store.user.data.nickname);
        loadData();
      } else {
        setFormError("Не удалось получить ваш никнейм");
      }
    } catch (err: any) {
      setFormError(err?.response?.data?.detail || "Ошибка регистрации");
    }
  };

  if (loading) {
    return <div className={styles.loading}>Загрузка деталей соревнования...</div>;
  }

  if (error || !detail) {
    return (
      <div className={styles.detailPage}>
        <Link to="/competitions" className={styles.backLink}>
          &larr; Назад к списку
        </Link>
        <div className={styles.error}>{error || "Соревнование не найдено"}</div>
      </div>
    );
  }

  const badge = getStatusBadge(detail.data.status);
  const formatDate = (dateStr: string) =>
    new Date(dateStr).toLocaleString("ru-RU", {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });

  const getCtfdLink = () => {
    const host = window.location.hostname;
    return `http://${host}:${detail?.data.port}`;
  };

  return (
    <div className={styles.detailPage}>
      <Link to="/competitions" className={styles.backLink}>
        &larr; Назад к списку соревнований
      </Link>

      <header className={styles.header}>
        <div className={styles.imageWrapper}>
          <img
            src={detail.data.image_path || "/assets/images/default_competition.jpg"}
            alt={detail.data.name}
            className={styles.image}
          />
        </div>
        <div className={styles.infoGroup}>
          <div className={styles.titleRow}>
            <h1 className={styles.title}>{detail.data.name}</h1>
            <span className={`${styles.badge} ${badge.className}`}>
              {badge.label}
            </span>
          </div>

          <div className={styles.metaGrid}>
            <div>
              <div className={styles.metaLabel}>Начало</div>
              <div className={styles.metaVal}>{formatDate(detail.data.start_at)}</div>
            </div>
            <div>
              <div className={styles.metaLabel}>Окончание</div>
              <div className={styles.metaVal}>{formatDate(detail.data.end_at)}</div>
            </div>
            <div>
              <div className={styles.metaLabel}>Участников</div>
              <div className={styles.metaVal}>{detail.data.member_count} чел.</div>
            </div>
          </div>
        </div>
      </header>

      <section className={styles.section}>
        <h2 className={styles.secTitle}>Описание состязания</h2>
        <p className={styles.descText}>{detail.data.description}</p>
      </section>

      {((detail.data.status?.toUpperCase() === "ACTIVE" || store.user?.data?.is_admin) && detail.data.port && (detail.user_registration.is_registered || store.user?.data?.is_admin)) && (
        <section className={styles.section}>
          <h2 className={styles.secTitle}>
            {store.user?.data?.is_admin ? "Вход на платформу CTFd (Доступно Администраторам)" : "Вход в соревнование"}
          </h2>
          <p className={styles.descText}>
            {store.user?.data?.is_admin 
              ? "Как администратор, вы имеете доступ к инстансу CTFd для загрузки тасков и настройки турнира."
              : "Турнир уже стартовал! Вы можете подключиться к платформе CTFd, где размещены все задания (Web, Reverse, Pwn, Crypto и др.)."
            }
          </p>
          <a
            href={getCtfdLink()}
            target="_blank"
            rel="noopener noreferrer"
            className={styles.ctfButton}
          >
            Открыть платформу CTFd &rarr;
          </a>
        </section>
      )}

      <section className={styles.section}>
        <h2 className={styles.secTitle}>Участие и регистрация</h2>
        {!store.isAuth ? (
          <div className={styles.registrationBox}>
            <p className={styles.descText}>
              Для участия в соревновании необходимо войти в свой аккаунт на платформе.
            </p>
            <Link to="/login" className={styles.submitBtn} style={{ width: "fit-content", textDecoration: "none" }}>
              Войти в аккаунт
            </Link>
          </div>
        ) : detail.user_registration.is_registered ? (
          <div className={styles.registrationBox}>
            <div className={styles.registeredAlert}>
              <span className={styles.descText}>Вы успешно зарегистрированы на турнир!</span>
              {detail.data.mode?.toUpperCase() !== "SOLO" && (
                <>
                  <span className={styles.teamNameAlert}>
                    Команда: {detail.user_registration.team_name}
                  </span>
                  <div style={{ marginTop: "0.5rem" }}>
                    <span className={styles.descText}>Поделитесь кодом с тиммейтами для вступления:</span>
                    <div className={styles.inviteCodeBox}>
                      <code>{detail.user_registration.invite_code}</code>
                    </div>
                  </div>
                </>
              )}
            </div>
          </div>
        ) : detail.data.status?.toUpperCase() === "COMPLETED" ? (
          <div className={styles.registrationBox}>
            <p className={styles.descText}>Регистрация завершена, соревнование окончено.</p>
          </div>
        ) : detail.data.mode?.toUpperCase() === "SOLO" ? (
          <div className={styles.registrationBox}>
            <p className={styles.descText}>
              Это индивидуальное соревнование. Нажмите кнопку ниже, чтобы принять участие.
            </p>
            {formError && <div style={{ color: "#ef4444", fontWeight: "bold", marginBottom: "1rem" }}>{formError}</div>}
            <button onClick={handleRegisterSolo} className={styles.submitBtn}>
              Участвовать
            </button>
          </div>
        ) : (
          <div className={styles.registrationBox}>
            <p className={styles.descText}>
              Вы еще не зарегистрированы в этом состязании. Создайте новую команду или введите код приглашения, полученный от вашего тиммейта.
            </p>
            {formError && <div style={{ color: "#ef4444", fontWeight: "bold" }}>{formError}</div>}
            <div className={styles.formGrid}>
              <form onSubmit={handleCreateTeam} className={styles.formCol}>
                <label className={styles.formLabel}>Создать новую команду</label>
                <div className={styles.formActions}>
                  <input
                    type="text"
                    placeholder="Название вашей команды"
                    value={newTeamName}
                    onChange={(e) => setNewTeamName(e.target.value)}
                    className={styles.input}
                    required
                  />
                  <button type="submit" className={styles.submitBtn}>
                    Создать
                  </button>
                </div>
              </form>

              <form onSubmit={handleJoinTeam} className={styles.formCol}>
                <label className={styles.formLabel}>Вступить в существующую по коду</label>
                <div className={styles.formActions}>
                  <input
                    type="text"
                    placeholder="Код приглашения"
                    value={inviteCode}
                    onChange={(e) => setInviteCode(e.target.value)}
                    className={styles.input}
                    required
                  />
                  <button type="submit" className={styles.submitBtn}>
                    Вступить
                  </button>
                </div>
              </form>
            </div>
          </div>
        )}
      </section>

      <section className={styles.section}>
        <h2 className={styles.secTitle}>Команды-участники ({teams.length})</h2>
        {teams.length === 0 ? (
          <p className={styles.descText}>Пока никто не зарегистрировался на это соревнование.</p>
        ) : (
          <table className={styles.teamsTable}>
            <thead>
              <tr>
                <th className={styles.th} style={{ width: "80px" }}>№</th>
                <th className={styles.th}>Команда</th>
                <th className={styles.th} style={{ width: "120px" }}>Участников</th>
              </tr>
            </thead>
            <tbody>
              {teams.map((t, idx) => (
                <tr key={t.id}>
                  <td className={styles.td}>#{idx + 1}</td>
                  <td className={styles.td} style={{ fontWeight: "bold", color: "var(--color-white-1)" }}>
                    {t.teamname}
                  </td>
                  <td className={styles.td}>{t.members_count} чел.</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </div>
  );
});

export default CompetitionDetail;
