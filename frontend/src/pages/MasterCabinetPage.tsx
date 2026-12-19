import { Navigate } from "react-router";
import { useMasterCabinet } from "@/api/useMasterCabinet";

export function MasterCabinetPage() {
  const { data, isPending, isError, error } = useMasterCabinet();

  if (isPending) {
    return <p>Проверяем доступ...</p>;
  }

  if (isError) {
    return <p role="alert">{error.message}</p>;
  }

  if (data.kind === "guest") {
    return <Navigate to="/login" replace />;
  }

  if (data.kind === "forbidden") {
    return <p role="alert">Доступ запрещён</p>;
  }

  return (
    <section>
      <h1>Кабинет мастера</h1>
      <p>{data.user.email}</p>
    </section>
  );
}
