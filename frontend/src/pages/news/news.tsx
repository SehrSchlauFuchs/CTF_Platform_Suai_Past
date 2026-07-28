import { useState, useEffect } from "react";
import { getNews } from "@/api";
import type { NewsItem } from "@/api";
import NewsCard from "@/components/NewsCard/NewsCard";
import ZoomModal from "@/components/ZoomModal/ZoomModal";
import styles from "./news.module.css";

export default function News() {
  const [news, setNews] = useState<NewsItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [selectedNews, setSelectedNews] = useState<NewsItem | null>(null);

  useEffect(() => {
    loadNews();
  }, []);

  const loadNews = async () => {
    try {
      setLoading(true);
      const data = await getNews();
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
              onNewsClick={() => setSelectedNews(item)}
            />
          ))}
        </div>
      )}

      {!loading && news.length === 0 && (
        <div className={styles.emptyState}>
          <p>Новости не найдены</p>
        </div>
      )}

      <ZoomModal
        isOpen={selectedNews !== null}
        onClose={() => setSelectedNews(null)}
        title={selectedNews?.data.title || ""}
        date={selectedNews?.data.created_at || ""}
        content={selectedNews?.data.text || ""}
      />
    </div>
  );
}
