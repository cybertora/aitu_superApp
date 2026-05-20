import { ReactNode } from 'react';

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-aitu-blue via-aitu-blue-dark to-aitu-blue-light p-4">
      <div className="w-full max-w-md">{children}</div>
    </div>
  );
}
