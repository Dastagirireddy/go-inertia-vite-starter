import { AppSidebar } from "@/components/app-sidebar"
import { SiteHeader } from "@/components/site-header"
import {
  SidebarInset,
  SidebarProvider,
} from "@/components/ui/sidebar"
import { usePage } from "@inertiajs/react"

export default function AppLayout({ children }) {
  const { auth, title } = usePage().props;
  const user = auth.user;

  return (
    <SidebarProvider>
      <AppSidebar user={user} variant="inset" />

      <SidebarInset className="flex flex-col min-h-screen">
        <SiteHeader title={title} />

        <main className="@container/main flex flex-1 flex-col overflow-auto w-full">
          <div className="flex flex-1 flex-col gap-4 p-4 md:gap-6 md:p-6">
            {children}
          </div>
        </main>
      </SidebarInset>
    </SidebarProvider>
  );
}
