import { useState, useEffect, useContext } from "react";
import { Context } from "@/App";
import { observer } from "mobx-react-lite";
import { getCompetitions, createCompetition, updateCompetition } from "@/api";
import type { Competition } from "@/api";
import styles from "./admin.module.css";

const Admin = observer(() => {
  const { store } = useContext(Context);
  const [activeTab, setActiveTab] = useState<"list" | "create">("list");
  const [competitions, setCompetitions] = useState<Competition[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Create Form State
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [startAt, setStartAt] = useState("");
  const [endAt, setEndAt] = useState("");
  const [status, setStatus] = useState("PLANNING");
  const [membersCount, setMembersCount] = useState(0);
  const [formError, setFormError] = useState<string | null>(null);
  const [formSuccess, setFormSuccess] = useState<string | null>(null);

  useEffect(() => {
    if (store.isAuth && store.user.data?.is_admin) {
      loadCompetitions();
    }
  }, [store.isAuth, store.user.data?.is_admin]);

  const loadCompetitions = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await getCompetitions();
      setCompetitions(data);
    } catch (err: any) {
      console.error(err);
      setError("Не удалось загрузить список соревнований");
    } finally {
      setLoading(false);
    }
  };

  const handleStatusChange = async (compId: number, newStatus: string) => {
    try {
      await updateCompetition(compId, { status: newStatus });
      loadCompetitions();
    } catch (err: any) {
      alert("Не удалось изменить статус соревнования: " + (err?.response?.data?.detail || err.message));
    }
  };

  const handleCreateCompetition = async (e: React.FormEvent) => {
    e.preventDefault();
    setFormError(null);
    setFormSuccess(null);

    if (!name.trim() || !description.trim() || !startAt || !endAt) {
      setFormError("Заполните все обязательные поля");
      return;
    }

    try {
      await createCompetition({
        name,
        description,
        start_at: new Date(startAt).toISOString(),
        end_at: new Date(endAt).toISOString(),
        members_count: Number(membersCount),
        status,
      });

      setFormSuccess("Соревнование успешно создано!");
      // Reset form
      setName("");
      setDescription("");
      setStartAt("");
      setEndAt("");
      setStatus("PLANNING");
      setMembersCount(0);

      // Refresh list
      loadCompetitions();
      // Switch tab after short delay
      setTimeout(() => {
        setActiveTab("list");
        setFormSuccess(null);
      }, 1500);
    } catch (err: any) {
      setFormError(err?.response?.data?.detail || "Ошибка при создании соревнования");
    }
  };

  if (!store.isAuth || !store.user.data?.is_admin) {
    return (
      <div className={styles.adminPage}>
        <div className={styles.accessDenied}>
          <h2 className={styles.deniedTitle}>Доступ ограничен</h2>
          <p className={styles.subtitle}>
            Данный раздел доступен только администраторам платформы SUAI-CTF.
          </p>
        </div>
      </div>
    );
  }

  const formatDate = (dateStr: string) =>
    new Date(dateStr).toLocaleString("ru-RU", {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });

  return (
    <div className={styles.adminPage}>
      <header className={styles.header}>
        <h1 className={styles.title}>Панель администратора</h1>
        <p className={styles.subtitle}>Управление жизненным циклом и турнирами киберполигона</p>
      </header>

      <div className={styles.tabs}>
        <button
          className={`${styles.tabBtn} ${activeTab === "list" ? styles.activeTab : ""}`}
          onClick={() => setActiveTab("list")}
        >
          Список соревнований
        </button>
        <button
          className={`${styles.tabBtn} ${activeTab === "create" ? styles.activeTab : ""}`}
          onClick={() => setActiveTab("create")}
        >
          Создать соревнование
        </button>
      </div>

      <div className={styles.contentSection}>
        {activeTab === "list" ? (
          <div>
            <div className={styles.listHeader}>
              <h2 className={styles.secTitle}>Управление турнирами</h2>
              <button onClick={loadCompetitions} className={styles.refreshBtn}>
                Обновить список
              </button>
            </div>

            {loading ? (
              <p>Загрузка соревнований...</p>
            ) : error ? (
              <p className={styles.errorMsg}>{error}</p>
            ) : competitions.length === 0 ? (
              <p>Соревнований пока нет.</p>
            ) : (
              <div className={styles.tableWrapper}>
                <table className={styles.adminTable}>
                  <thead>
                    <tr>
                      <th className={styles.th}>ID</th>
                      <th className={styles.th}>Название</th>
                      <th className={styles.th}>Период проведения</th>
                      <th className={styles.th}>Игроков</th>
                      <th className={styles.th}>Текущий Статус</th>
                    </tr>
                  </thead>
                  <tbody>
                    {competitions.map((comp) => (
                      <tr key={comp.id}>
                        <td className={styles.td}>#{comp.id}</td>
                        <td className={styles.td}>
                          <span className={styles.compName}>{comp.data.name}</span>
                        </td>
                        <td className={styles.td} style={{ fontSize: "0.9rem" }}>
                          {formatDate(comp.data.start_at)} — {formatDate(comp.data.end_at)}
                        </td>
                        <td className={styles.td}>{comp.data.member_count} чел.</td>
                        <td className={styles.td}>
                          <select
                            value={comp.data.status}
                            onChange={(e) => handleStatusChange(comp.id, e.target.value)}
                            className={styles.statusSelect}
                          >
                            <option value="PLANNING">В разработке (PLANNING)</option>
                            <option value="SCHEDULED">Запланировано (SCHEDULED)</option>
                            <option value="ACTIVE">Идет (ACTIVE)</option>
                            <option value="COMPLETED">Завершено (COMPLETED)</option>
                          </select>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        ) : (
          <div>
            <h2 className={styles.secTitle} style={{ marginBottom: "2rem" }}>
              Новое соревнование
            </h2>

            {formError && <p className={styles.errorMsg}>{formError}</p>}
            {formSuccess && <p className={styles.successMsg}>{formSuccess}</p>}

            <form onSubmit={handleCreateCompetition} className={styles.createForm}>
              <div className={styles.formGroup}>
                <label className={styles.label}>Название соревнования *</label>
                <input
                  type="text"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  className={styles.input}
                  placeholder="Например: Cyber Arena 2026"
                  required
                />
              </div>

              <div className={styles.formGroup}>
                <label className={styles.label}>Описание *</label>
                <textarea
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  className={styles.textarea}
                  placeholder="Опишите регламент, правила и категории заданий"
                  rows={5}
                  required
                />
              </div>

              <div className={styles.grid2}>
                <div className={styles.formGroup}>
                  <label className={styles.label}>Дата и время начала *</label>
                  <input
                    type="datetime-local"
                    value={startAt}
                    onChange={(e) => setStartAt(e.target.value)}
                    className={styles.input}
                    required
                  />
                </div>

                <div className={styles.formGroup}>
                  <label className={styles.label}>Дата и время окончания *</label>
                  <input
                    type="datetime-local"
                    value={endAt}
                    onChange={(e) => setEndAt(e.target.value)}
                    className={styles.input}
                    required
                  />
                </div>
              </div>

              <div className={styles.grid2}>
                <div className={styles.formGroup}>
                  <label className={styles.label}>Начальный статус</label>
                  <select
                    value={status}
                    onChange={(e) => setStatus(e.target.value)}
                    className={styles.select}
                  >
                    <option value="PLANNING">В разработке (PLANNING)</option>
                    <option value="SCHEDULED">Запланировано (SCHEDULED)</option>
                    <option value="ACTIVE">Идет (ACTIVE)</option>
                    <option value="COMPLETED">Завершено (COMPLETED)</option>
                  </select>
                </div>

                <div className={styles.formGroup}>
                  <label className={styles.label}>Ожидаемое число участников</label>
                  <input
                    type="number"
                    value={membersCount}
                    onChange={(e) => setMembersCount(Number(e.target.value))}
                    className={styles.input}
                    min={0}
                  />
                </div>
              </div>

              <button type="submit" className={styles.submitBtn}>
                Создать турнир
              </button>
            </form>
          </div>
        )}
      </div>
    </div>
  );
});

export default Admin;
