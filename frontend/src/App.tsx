import { Route, Routes } from "react-router";
import { Layout } from "@/components/Layout";
import { HomePage } from "@/pages/HomePage";
import { StatusPage } from "@/pages/StatusPage";
import { NotFoundPage } from "@/pages/NotFoundPage";
import { LoginPage } from "./pages/LoginPage";
import { MasterCabinetPage } from "./pages/MasterCabinetPage";

export default function App() {
  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<HomePage />} />
        <Route path="status" element={<StatusPage />} />
        <Route path="master" element={<MasterCabinetPage />} />
        <Route path="*" element={<NotFoundPage />} />
        <Route path="login" element={<LoginPage />} />
      </Route>
    </Routes>
  );
}
