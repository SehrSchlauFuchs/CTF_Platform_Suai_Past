import { useState, useEffect } from "react";
import { getNews } from "@/api";
import type { NewsItem } from "@/api";
import NewsCard from "@/components/NewsCard/NewsCard";
import styles from "./news.module.css";

export default function News() {
  const [news, setNews] = useState<NewsItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState<"all" | "upcoming" | "past">("all");

  useEffect(() => {
    loadNews();
  }, [filter]);

  const loadNews = async () => {
    try {
      setLoading(true);
      let data;
      data = await getNews();

      setNews(data);
    } catch (error) {
      console.error("Error loading news:", error);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className={styles.newsPage}>
      <header className={styles.newsHeader}>
        <h1 className="text3xl fontBold textWhite">Новости</h1>
        <p className="textWhite">
          Актуальные новости о предстоящих и прошедших CTF соревнованиях
        </p>
      </header>
      {loading ? (
        <div className={styles.loading}>Загрузка новостей...</div>
      ) : (
        <div className={styles.newsGrid}>
          {news.map((item) => (
            <NewsCard
              key={item.id}
              id={item.id}
              title={item.data.title}
              content={item.data.text}
              image={""}
              date={item.data.created_at}
              type={item.data.status}
            />
          ))}
        </div>
      )}

      {!loading && news.length === 0 && (
        <div className={styles.emptyState}>
          <p>Новости не найдены</p>
        </div>
      )}
    </div>
  );
}
