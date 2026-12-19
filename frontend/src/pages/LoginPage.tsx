import { useMe } from "@/api/useMe";
import { LoginForm } from "./LoginForm";
import { useLogout } from "@/api/useLogout";
import { NavLink } from "react-router";

export function LoginPage() {
  const { data, isPending, isError, error } = useMe();
  const logout = useLogout();

  if (isPending) return <p>Проверяем сессию…</p>;

  if (isError) return <p>{error.message}</p>;

  return (
    <section>
      <h1>Вход</h1>
      {data === null ? (
        <LoginForm />
      ) : (
        <div>
          <p>Вы вошли как {data.email}</p>
          {(data.role === "admin" || data.role === "master") && (
            <NavLink to="/master">Кабинет</NavLink>
          )}
          <button
            type="button"
            onClick={() => logout.mutate()}
            disabled={logout.isPending}
          >
            {logout.isPending ? "Выходим..." : "Выйти"}
          </button>
          {logout.error && <p role="alert">{logout.error.message}</p>}
        </div>
      )}
    </section>
  );
}
