import { useQuery } from "@tanstack/react-query";
import { api } from "./client";

export function useMe() {
  return useQuery({
    queryKey: ["me"],
    queryFn: async () => {
      const { data, response } = await api.GET("/api/v1/auth/me");

      if (response.status === 401) return null;
      if (response.status === 200 && data) return data;

      throw new Error(`Не удалось проверить сессию (HTTP ${response.status})`);
    },
  });
}
