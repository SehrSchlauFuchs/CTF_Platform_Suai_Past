import { Outlet } from "react-router-dom";
import styles from "./MainLayout.module.css";
import Footer from "../Footer/Footer";

export default function MainLayout() {
  return (
    <div className={styles.layoutWrapper}>
      <main className={styles.content}>
        <Outlet />
      </main>
      <Footer />
    </div>
  );
}
