import { useState } from "react";
import CompetitionCard from "@/components/CompetitionCard/CompetitionCard";
import { useCompetitions } from "@/components/CompetitionCard/useCompetitions";
import { competitionFilters } from "@/components/CompetitionCard/competitionFilters";
import ZoomModal from "@/components/ZoomModal/ZoomModal";
import type { Competition } from "@/api";
import styles from "./competitons.module.css";

const mockScoreboards: Record<number, { rank: number; team: string; score: number; solved: number }[]> = {
  4: [
    { rank: 1, team: "GUAP_Hackers", score: 2500, solved: 10 },
    { rank: 2, team: "SPBCTF_Beginners", score: 1800, solved: 7 },
    { rank: 3, team: "Void_Team", score: 1500, solved: 6 },
    { rank: 4, team: "RedCadets", score: 1100, solved: 4 },
  ],
};

const getScoreboard = (id: number) => {
  return (
    mockScoreboards[id] || [
      { rank: 1, team: "Cyber_Knights", score: 3200, solved: 12 },
      { rank: 2, team: "GUAP_Hackers", score: 2800, solved: 10 },
      { rank: 3, team: "NullPointer", score: 2100, solved: 8 },
      { rank: 4, team: "Root_Access", score: 1700, solved: 6 },
    ]
  );
};

export default function Competitions() {
  const { competitions, filter, setFilter } = useCompetitions();
  const [selectedComp, setSelectedComp] = useState<Competition | null>(null);

  const handleShowScoreboard = (comp: Competition) => {
    setSelectedComp(comp);
  };

  const scoreboardData = selectedComp ? getScoreboard(selectedComp.id) : [];

  return (
    <div className={styles.competitionsPage}>
      <header className={styles.header}>
        <span className={styles.headerTitle}>Соревнования</span>
        <span className={styles.headerDescription}>
          Участвуй в CTF соревнованиях и улучшай свои навыки{" "}
          <span className={styles.headerDescriptionBlue}>
            кибербезопасности
          </span>
        </span>
      </header>
      <div className={styles.filters}>
        {competitionFilters.map((filterOption) => (
          <button
            key={filterOption.value}
            className={`${styles.filterButton} ${
              filter === filterOption.value ? styles.active : ""
            }`}
            onClick={() => setFilter(filterOption.value)}
          >
            {filterOption.label}
          </button>
        ))}
      </div>
      <div className={styles.competitionsGrid}>
        {competitions.map((competition) => (
          <CompetitionCard
            key={competition.id}
            competition={competition}
            onShowScoreboard={handleShowScoreboard}
          />
        ))}
      </div>

      <ZoomModal
        isOpen={selectedComp !== null}
        onClose={() => setSelectedComp(null)}
        title={`Итоговая таблица: ${selectedComp?.data.name || ""}`}
        date={selectedComp?.data.end_at}
      >
        <div style={{ marginTop: "1rem" }}>
          <p style={{ color: "var(--color-grey-1)", lineHeight: "1.5" }}>
            Турнир успешно завершился. Ниже приведена финальная таблица результатов (Scoreboard) лидеров киберполигона ГУАП:
          </p>
          <table className={styles.resultsTable}>
            <thead>
              <tr>
                <th className={styles.th} style={{ width: "80px" }}>Место</th>
                <th className={styles.th}>Команда</th>
                <th className={styles.th} style={{ width: "120px" }}>Очки (XP)</th>
                <th className={styles.th} style={{ width: "120px" }}>Решено</th>
              </tr>
            </thead>
            <tbody>
              {scoreboardData.map((row) => {
                let rankClass = "";
                if (row.rank === 1) rankClass = styles.rank1;
                else if (row.rank === 2) rankClass = styles.rank2;
                else if (row.rank === 3) rankClass = styles.rank3;

                return (
                  <tr key={row.rank}>
                    <td className={`${styles.td} ${rankClass}`}>#{row.rank}</td>
                    <td className={styles.td} style={{ fontWeight: "bold", color: "var(--color-white-1)" }}>
                      {row.team}
                    </td>
                    <td className={styles.td} style={{ color: "var(--color-green)", fontFamily: "Share Tech Mono, monospace" }}>
                      {row.score}
                    </td>
                    <td className={styles.td}>{row.solved} тасков</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      </ZoomModal>
    </div>
  );
}
