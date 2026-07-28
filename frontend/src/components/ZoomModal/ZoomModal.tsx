import { useEffect, useState } from "react";
import styles from "./ZoomModal.module.css";

interface ZoomModalProps {
  isOpen: boolean;
  onClose: () => void;
  title: string;
  date?: string;
  image?: string;
  content?: string;
  children?: React.ReactNode;
}

export default function ZoomModal({
  isOpen,
  onClose,
  title,
  date,
  image,
  content,
  children,
}: ZoomModalProps) {
  const [shouldRender, setShouldRender] = useState(isOpen);
  const [active, setActive] = useState(false);

  useEffect(() => {
    if (isOpen) {
      setShouldRender(true);
      const timer = setTimeout(() => setActive(true), 10);
      return () => clearTimeout(timer);
    } else {
      setActive(false);
      const timer = setTimeout(() => setShouldRender(false), 300);
      return () => clearTimeout(timer);
    }
  }, [isOpen]);

  useEffect(() => {
    if (shouldRender) {
      document.body.style.overflow = "hidden";
    } else {
      document.body.style.overflow = "unset";
    }
    return () => {
      document.body.style.overflow = "unset";
    };
  }, [shouldRender]);

  if (!shouldRender) return null;

  const formattedDate = date ? new Date(date).toLocaleDateString("ru-RU") : "";

  return (
    <div className={`${styles.overlay} ${active ? styles.active : ""}`} onClick={onClose}>
      <div className={`${styles.modalContainer} ${active ? styles.active : ""} cyber-chamfer`} onClick={(e) => e.stopPropagation()}>
        <button className={styles.closeBtn} onClick={onClose}>
          &times;
        </button>

        <div className={styles.scrollContent}>
          {image && (
            <div className={styles.modalImageWrapper}>
              <img src={image} alt={title} className={styles.modalImage} />
            </div>
          )}

          <header className={styles.modalHeader}>
            <h2 className={styles.modalTitle}>{title}</h2>
            {formattedDate && <span className={styles.modalDate}>{formattedDate}</span>}
          </header>

          <article className={styles.modalBody}>
            {children ? children : <p className={styles.modalText}>{content}</p>}
          </article>

          {/* Comments Section placeholder for future task */}
          <section className={styles.commentsSection}>
            <h3 className={styles.commentsTitle}>Комментарии</h3>
            <div className={styles.commentInputWrapper}>
              <textarea 
                className={`${styles.commentInput} cyber-chamfer-sm`}
                placeholder="Напишите комментарий..." 
                rows={3}
              />
              <button className={`${styles.commentSubmitBtn} cyber-chamfer-sm`}>Отправить</button>
            </div>
            <div className={styles.commentsList}>
              <p className={styles.noCommentsText}>Комментариев пока нет. Станьте первым!</p>
            </div>
          </section>
        </div>
      </div>
    </div>
  );
}
