import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/api/client";

type LoginValues = {
  email: string;
  password: string;
};

export function useLogin() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (values: LoginValues) => {
      const { response } = await api.POST("/api/v1/auth/login", {
        body: values,
      });

      if (response.status === 401) throw new Error("Неверный email или пароль");
      if (response.status === 400) throw new Error("Проверьте email и пароль");
      if (response.status === 429) {
        const retryAfterRaw = response.headers.get("Retry-After");
        const retryAfterSeconds = Number(retryAfterRaw);
        const retryDelayText =
          Number.isSafeInteger(retryAfterSeconds) &&
          retryAfterSeconds > 0 &&
          /^[0-9]+$/.test(String(retryAfterRaw))
            ? `${retryAfterRaw} с`
            : "минуту";
        throw new Error(
          `Слишком много попыток входа. Попробуйте через ${retryDelayText}.`,
        );
      }
      if (response.status !== 204) throw new Error("Не удалось войти");
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["me"], exact: true });
    },
  });
}
