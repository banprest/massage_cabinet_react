import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { http, HttpResponse } from "msw";
import { renderAt } from "@/test/renderAt";
import { server } from "@/test/server";

describe("MasterCabinetPage", () => {
  const cabinetUrl = "*/api/v1/master/cabinet";
  const meUrl = "*/api/v1/auth/me";

  it("shows the master's email", async () => {
    server.use(
      http.get(cabinetUrl, () =>
        HttpResponse.json({
          id: 42,
          email: "master@example.test",
          role: "master",
        }),
      ),
    );

    renderAt("/master");

    const heading = await screen.findByRole("heading", {
      name: "Кабинет мастера",
    });

    expect(heading).toBeInTheDocument();

    expect(screen.getByText("master@example.test")).toBeInTheDocument();
  });

  it("shows access denied for a client", async () => {
    server.use(
      http.get(
        cabinetUrl,
        () =>
          new HttpResponse(null, {
            status: 403,
          }),
      ),
    );

    renderAt("/master");

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Доступ запрещён");
    expect(
      screen.queryByRole("heading", {
        name: "Кабинет мастера",
      }),
    ).not.toBeInTheDocument();
  });

  it("redirects a guest to login", async () => {
    server.use(
      http.get(cabinetUrl, () => new HttpResponse(null, { status: 401 })),
      http.get(meUrl, () => new HttpResponse(null, { status: 401 })),
    );
    renderAt("/master");

    const loginButton = await screen.findByRole("button", {
      name: "Войти",
    });

    expect(loginButton).toBeInTheDocument();
    expect(
      screen.queryByRole("heading", {
        name: "Вход",
      }),
    ).toBeInTheDocument();
  });

  it("shows a server error", async () => {
    server.use(
      http.get(cabinetUrl, () => new HttpResponse(null, { status: 500 })),
    );
    renderAt("/master");

    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent(/500/);
    expect(
      screen.queryByRole("heading", {
        name: "Войти",
      }),
    ).not.toBeInTheDocument();
  });
});
