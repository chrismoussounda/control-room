import { createFileRoute } from "@tanstack/react-router";
import { LoginScreen } from "@/components/auth/login-screen";

export const Route = createFileRoute("/login")({ component: LoginScreen });
