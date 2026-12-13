import { Link, Outlet, useMatch, useParams } from 'react-router-dom';
import { ThemeToggle } from '@/components/shared/ThemeToggle';
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import { Separator } from '@/components/ui/separator';
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar';
import { Skeleton } from '@/components/ui/skeleton';
import { usePlanQuery, useTaskQuery } from '@/features/plans';
import { AppSidebar } from './AppSidebar';

function AppBreadcrumb() {
  const { planId } = useParams<{ planId: string }>();
  const { taskId } = useParams<{ taskId: string }>();
  const isPlansIndex = Boolean(useMatch('/plans'));
  const planQuery = usePlanQuery(planId);
  const taskQuery = useTaskQuery(planId, taskId);

  return (
    <Breadcrumb>
      <BreadcrumbList>
        <BreadcrumbItem className="hidden md:inline-flex">
          <BreadcrumbLink asChild>
            <Link to="/plans">Visual Coordinator</Link>
          </BreadcrumbLink>
        </BreadcrumbItem>
        <BreadcrumbSeparator className="hidden md:inline-flex" />
        {planId ? (
          <>
            <BreadcrumbItem>
              <BreadcrumbLink asChild>
                <Link to="/plans">Planos</Link>
              </BreadcrumbLink>
            </BreadcrumbItem>
            <BreadcrumbSeparator />
            <BreadcrumbItem>
              {planQuery.isPending ? (
                <Skeleton className="h-4 w-32" />
              ) : taskId ? (
                <BreadcrumbLink asChild>
                  <Link to={`/plans/${planId}`}>{planQuery.data?.plan.title ?? planId}</Link>
                </BreadcrumbLink>
              ) : (
                <BreadcrumbPage>{planQuery.data?.plan.title ?? planId}</BreadcrumbPage>
              )}
            </BreadcrumbItem>
            {taskId ? (
              <>
                <BreadcrumbSeparator />
                <BreadcrumbItem>
                  {taskQuery.isPending ? (
                    <Skeleton className="h-4 w-40" />
                  ) : (
                    <BreadcrumbPage>{taskQuery.data?.task.title ?? taskId}</BreadcrumbPage>
                  )}
                </BreadcrumbItem>
              </>
            ) : null}
          </>
        ) : (
          <BreadcrumbItem>
            <BreadcrumbPage>{isPlansIndex ? 'Planos' : 'Página não encontrada'}</BreadcrumbPage>
          </BreadcrumbItem>
        )}
      </BreadcrumbList>
    </Breadcrumb>
  );
}

export function AppLayout() {
  return (
    <SidebarProvider>
      <AppSidebar />
      <SidebarInset>
        <header className="flex h-16 shrink-0 items-center gap-2 border-b px-4">
          <SidebarTrigger className="-ml-1" />
          <Separator orientation="vertical" className="mr-2 data-[orientation=vertical]:h-4" />
          <AppBreadcrumb />
          <div className="ml-auto flex items-center gap-2">
            <ThemeToggle />
          </div>
        </header>
        <main className="flex flex-1 flex-col gap-4 p-4 md:p-6">
          <Outlet />
        </main>
      </SidebarInset>
    </SidebarProvider>
  );
}
