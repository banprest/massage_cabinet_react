import type { SubmitEvent } from "react";
import { useLogin } from "@/api/useLogin";

export function LoginForm() {
  const login = useLogin();

  function handleSubmit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();

    const fields = new FormData(event.currentTarget);

    login.mutate({
      email: String(fields.get("email") ?? ""),
      password: String(fields.get("password") ?? ""),
    });
  }

  return (
    <form onSubmit={handleSubmit}>
      <label>
        Email
        <input name="email" type="email" autoComplete="username" required />
      </label>
      <label>
        Пароль
        <input
          name="password"
          type="password"
          autoComplete="current-password"
          required
        />
      </label>

      <button type="submit" disabled={login.isPending}>
        {login.isPending ? "Входим..." : "Войти"}
      </button>

      {login.error && <p role="alert">{login.error.message}</p>}
    </form>
  );
}
