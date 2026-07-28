import styles from "./CompetitionCard.module.css";
import type { Competition } from "@/api";
import { useContext, useState } from "react";
import { Context } from "@/App";
import ParticipantsIcon from "@/assets/icons/ParticipantsIcon";
import { useNavigate } from "react-router-dom";

interface Props {
  competition: Competition;
  onShowScoreboard?: (competition: Competition) => void;
}

export const getStatusInfo = (status: string) => {
  switch (status?.toUpperCase()) {
    case "PLANNING":
      return {
        label: "Планируемое",
        status: "planning",
        className: styles.upcoming,
      };
    case "SCHEDULED":
      return {
        label: "Запланированное",
        status: "scheduled",
        className: styles.upcoming,
      };
    case "ACTIVE":
      return {
        label: "Идет",
        status: "active",
        className: styles.active,
      };
    case "COMPLETED":
      return {
        label: "Завершено",
        status: "completed",
        className: styles.completed,
      };
    default:
      return {
        label: "Неизвестно",
        status: "unknown",
        className: "",
      };
  }
};

export default function CompetitionCard({ competition, onShowScoreboard }: Props) {
  const navigate = useNavigate();
  const { store } = useContext(Context);
  const [showAuthWarning, setShowAuthWarning] = useState(false);

  const formatDate = (date: string) =>
    new Date(date).toLocaleDateString("ru-RU");
  const statusInfo = getStatusInfo(competition.data.status);
  const isCompleted = statusInfo.status === "completed";
  const canRegister = statusInfo.status === "scheduled" || statusInfo.status === "active";
  const canParticipate = statusInfo.status === "active";

  const handleCardClick = () => {
    if (isCompleted && onShowScoreboard) {
      onShowScoreboard(competition);
      return;
    }
    if (!store.isAuth) {
      setShowAuthWarning(true);
    } else {
      navigate(`/competitions/${competition.id}`);
    }
  };

  const handleActionClick = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (!store.isAuth) {
      setShowAuthWarning(true);
    } else {
      navigate(`/competitions/${competition.id}`);
    }
  };

  const handleResultsClick = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (onShowScoreboard) {
      onShowScoreboard(competition);
    }
  };

  return (
    <div className={styles.competitionCard} onClick={handleCardClick} style={{ cursor: "pointer" }}>
      {showAuthWarning && (
        <div 
          className={styles.authWarningOverlay} 
          onClick={(e) => {
            e.stopPropagation();
            setShowAuthWarning(false);
          }}
        >
          <div className={styles.authWarningBox}>
            <span className={styles.authWarningText}>доступно только зарегистрированным пользователям</span>
            <button className={styles.authWarningClose}>Закрыть</button>
          </div>
        </div>
      )}
      <header className={styles.cardHeader}>
        <div className={styles.title}>
          <span className={styles.titleLabel}>{competition.data.name}</span>
          <div className={styles.titleDescription}>
            {competition.data.description}
          </div>
        </div>
        <span className={`${styles.status} ${statusInfo.className}`}>
          {statusInfo.label}
        </span>
      </header>

      <div className={styles.dates}>
        <div className={styles.dateItem}>
          <span className={styles.dateLabel}>Начало:</span>
          <span className={styles.dateValue}>
            {formatDate(competition.data.start_at)}
          </span>
        </div>
        <div className={styles.dateItem}>
          <span className={styles.dateLabel}>Конец:</span>
          <span className={styles.dateValue}>
            {formatDate(competition.data.end_at)}
          </span>
        </div>
      </div>

      <div className={styles.actions}>
        {canRegister ? (
          <button
            className={`${styles.registerButton} ${styles.registerButtonActive}`}
            onClick={handleActionClick}
          >
            Зарегистрироваться
          </button>
        ) : (
          <button className={`${styles.registerButton} ${styles.nonactive}`} onClick={(e) => e.stopPropagation()}>
            Зарегистрироваться
          </button>
        )}
        {canParticipate ? (
          <button
            className={`${styles.participateButton} ${styles.participateButtonActive}`}
            onClick={handleActionClick}
          >
            Участвовать
          </button>
        ) : (
          <button className={`${styles.participateButton} ${styles.nonactive}`} onClick={(e) => e.stopPropagation()}>
            Участвовать
          </button>
        )}
      </div>
      <div className={styles.footer}>
        <div className={styles.participants}>
          <ParticipantsIcon />
          Участников: {competition.data.member_count}
        </div>

        {isCompleted && (
          <button
            className={styles.resultsBtn}
            onClick={handleResultsClick}
          >
            Результаты
          </button>
        )}
      </div>
    </div>
  );
}
