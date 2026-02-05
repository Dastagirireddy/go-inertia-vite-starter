import { LoginForm } from "@/components/login-form";

export default function Login() {
  return (
    <div className="bg-background">
      <div className="flex min-h-svh w-full items-center justify-center p-6 md:p-10">
        <LoginForm />
      </div>
    </div>
  );
}