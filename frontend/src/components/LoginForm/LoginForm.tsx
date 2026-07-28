import { Link } from "react-router-dom";

import styles from "./LoginForm.module.css";

import { useContext, useState } from "react";
import { Context } from "@/App";
import { observer } from "mobx-react-lite";

import LineIcon from "@/assets/icons/LineIcon";
import RequiredIcon from "@/assets/icons/RequiredIcon";

import { useNavigate } from "react-router-dom";
import { useForm, type SubmitHandler } from "react-hook-form";

interface IForm {
  email: string;
  password: string;
}

function LoginForm() {
  const navigate = useNavigate();
  const [showPassword, setShowPassword] = useState(false);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitted },
    setError,
  } = useForm<IForm>({
    mode: "onChange",
  });

  const firstErrorEntry = isSubmitted ? Object.entries(errors)[0] : null;
  const firstError = firstErrorEntry
    ? { name: firstErrorEntry[0], error: firstErrorEntry[1] }
    : null;

  const { store } = useContext(Context);

  const onSubmit: SubmitHandler<IForm> = async (data) => {
    const res = await store.login(data["email"], data["password"]);
    if (res) {
      reset();
      navigate("/");
    } else {
      setError("password", {
        type: "server",
        message: "Неверная почта или пароль",
      });
    }
  };

  return (
    <div className={styles.loginForm}>
      <header className={styles.header}>
        <p className={styles.title}>Вход</p>
        <p className={styles.description}>Введите ваши данные для входа</p>
      </header>
      <form
        noValidate
        onSubmit={handleSubmit(onSubmit)}
        className={styles.formGroup}
      >
        <div className={`${styles.form}`}>
          <div className={styles.formLabel}>
            <label className={styles.formLabelText} htmlFor="email">
              Электронная почта
            </label>
            <RequiredIcon />
          </div>
          <input
            type="email"
            placeholder={"example@guap.ru"}
            {...register("email", {
              required: "Почта обязательна",
              pattern: {
                value: /^([a-zA-Z0-9._-]+@[a-zA-Z0-9._-]+\.[a-zA-Z0-9_-]+)$/,
                message: "Некорректный формат почты",
              },
            })}
            className={`${styles.formInput}`}
          />
        </div>
        <div className={`${styles.form}`}>
          <div className={styles.formLabel}>
            <label className={styles.formLabelText} htmlFor="password">
              Пароль
            </label>
            <RequiredIcon />
          </div>
          <div className={styles.passwordContainer}>
            <input
              type={showPassword ? "text" : "password"}
              placeholder={"Введите ваш пароль"}
              {...register("password", {
                required: "Пароль обязателен",
              })}
              className={`${styles.formInput} ${styles.passwordInput}`}
            />
            <button
              type="button"
              className={styles.showPasswordBtn}
              onClick={() => setShowPassword(!showPassword)}
            >
              {showPassword ? (
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M9.88 9.88a3 3 0 1 0 4.24 4.24"/>
                  <path d="M10.73 5.08A10.43 10.43 0 0 1 12 5c7 0 10 7 10 7a13.16 13.16 0 0 1-1.67 2.68"/>
                  <path d="M6.61 6.61A13.52 13.52 0 0 0 2 12s3 7 10 7a9.74 9.74 0 0 0 5.39-1.61"/>
                  <line x1="2" y1="2" x2="22" y2="22"/>
                </svg>
              ) : (
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <path d="M2 12s3-7 10-7 10 7 10 7-3 7-10 7-10-7-10-7Z"/>
                  <circle cx="12" cy="12" r="3"/>
                </svg>
              )}
            </button>
          </div>
          {firstError && (
            <span className={styles.error}>{firstError.error.message}</span>
          )}
        </div>
        <div className={styles.formOptions}>
          <label className={styles.checkboxLabel}>
            <input type="checkbox" className={styles.checkbox} />
            <span className={styles.checkboxLabel}>Запомнить меня</span>
          </label>

          <Link to="/forgot-password" className={styles.forgotPassword}>
            Забыли пароль?
          </Link>
        </div>

        <button type="submit" className={styles.submitButton}>
          Войти
        </button>
      </form>

      <footer className={styles.footer}>
        <LineIcon />
        <p>
          Нажимая "Войти", вы принимаете
          <span
            className={styles.clickableText}
            onClick={() => {
              navigate("/");
            }}
          >
            {" пользовательское соглашение "}
          </span>
          и
          <span
            className={styles.clickableText}
            onClick={() => {
              navigate("/");
            }}
          >
            {" политику конфиденциальности "}
          </span>
        </p>
      </footer>
    </div>
  );
}

export default observer(LoginForm);
