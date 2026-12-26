import { fireEvent, screen } from "@testing-library/react";
import { expect, it } from "vitest";
import { http, HttpResponse } from "msw";
import { renderAt } from "@/test/renderAt";
import { server } from "@/test/server";

async function submitLogin() {
  const email = await screen.findByLabelText("Email");

  fireEvent.change(email, {
    target: {
      value: "demo@example.test",
    },
  });

  fireEvent.change(screen.getByLabelText("Пароль"), {
    target: {
      value: "test-password",
    },
  });

  fireEvent.click(
    screen.getByRole("button", {
      name: "Войти",
    }),
  );
}

const fallback = "Слишком много попыток входа. Попробуйте через минуту.";
const cases = [
  {
    name: "missing retry-after",
    raw: null,
    expected: fallback,
  },
  {
    name: "valid retry-after",
    raw: "17",
    expected: "Слишком много попыток входа. Попробуйте через 17 с.",
  },
  {
    name: "invalid retry-after value",
    raw: "abc",
    expected: fallback,
  },
  {
    name: "zero retry-after value",
    raw: "0",
    expected: fallback,
  },
];

it("updates the error after retrying login", async () => {
  server.use(
    http.get("*/api/v1/auth/me", () => new HttpResponse(null, { status: 401 })),
    http.post(
      "*/api/v1/auth/login",
      () => HttpResponse.text("too many requests\n", { status: 429 }),
      { once: true },
    ),
    http.post(
      "*/api/v1/auth/login",
      () => HttpResponse.text(null, { status: 401 }),
      { once: true },
    ),
  );

  renderAt("/login");

  await submitLogin();

  const alert = await screen.findByRole("alert");
  expect(alert).toHaveTextContent(fallback);

  expect(screen.getByRole("button", { name: "Войти" })).toBeEnabled();

  await submitLogin();

  const newAlert = await screen.findByText("Неверный email или пароль");
  expect(newAlert).toHaveTextContent("Неверный email или пароль");
  expect(screen.queryByText(fallback)).not.toBeInTheDocument();
});

it.each(cases)("429: $name", async ({ raw, expected }) => {
  const headers = new Headers();

  if (raw !== null) {
    headers.set("Retry-After", raw);
  }

  server.use(
    http.get("*/api/v1/auth/me", () => new HttpResponse(null, { status: 401 })),

    http.post("*/api/v1/auth/login", () =>
      HttpResponse.text("too many requests\n", {
        status: 429,
        headers: headers,
      }),
    ),
  );
  renderAt("/login");

  await submitLogin();

  const alert = await screen.findByRole("alert");
  expect(alert).toHaveTextContent(expected);

  expect(screen.getByRole("button", { name: "Войти" })).toBeEnabled();
});
