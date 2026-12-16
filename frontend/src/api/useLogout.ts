import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/api/client";

export function useLogout() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const { response } = await api.POST("/api/v1/auth/logout");

      if (response.status !== 204) {
        throw new Error("Не удалось выйти. Попробуйте ещё раз.");
      }
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["me"], exact: true });
    },
  });
}
