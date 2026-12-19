import { useQuery } from "@tanstack/react-query";
import { api } from "./client";

export function useMasterCabinet() {
  return useQuery({
    queryKey: ["masterCabinet"],
    retry: false,
    gcTime: 0,
    queryFn: async ({ signal }) => {
      const { data, response } = await api.GET("/api/v1/master/cabinet", {
        signal,
      });
      if (response.status === 401) {
        return { kind: "guest" } as const;
      }

      if (response.status === 403) {
        return { kind: "forbidden" } as const;
      }

      if (response.status === 200 && data) {
        return { kind: "allowed", user: data } as const;
      }

      throw new Error(`Не удалось открыть кабинет (HTTP ${response.status})`);
    },
  });
}
