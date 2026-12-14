import { AppSidebar } from '@/components/app-sidebar';
import { sections, type Section } from '@/components/nav-main';
import { SidebarProvider, SidebarTrigger, SidebarInset } from '@/components/ui/sidebar';
import { TooltipProvider } from '@/components/ui/tooltip';
import { Separator } from '@/components/ui/separator';
import {
  Breadcrumb,
  BreadcrumbList,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbSeparator,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb';

export function Dashboard({
  section,
  email,
  onSignOut,
}: {
  section: Section;
  email: string;
  onSignOut: () => void;
}) {
  return (
    <TooltipProvider>
      <SidebarProvider>
        <AppSidebar section={section} email={email} onSignOut={onSignOut} />
        <SidebarInset>
          <header className="flex h-16 shrink-0 items-center gap-2 px-4 transition-[width,height] group-has-data-[collapsible=icon]/sidebar-wrapper:h-12">
            <SidebarTrigger className="-ml-1" />
            <Separator orientation="vertical" className="mr-2 data-[orientation=vertical]:h-4" />
            <Breadcrumb>
              <BreadcrumbList>
                <BreadcrumbItem>
                  <BreadcrumbLink href="/dashboard/">Back office</BreadcrumbLink>
                </BreadcrumbItem>
                <BreadcrumbSeparator />
                <BreadcrumbItem>
                  <BreadcrumbPage>{sections[section].title}</BreadcrumbPage>
                </BreadcrumbItem>
              </BreadcrumbList>
            </Breadcrumb>
          </header>
          <div className="flex flex-1 flex-col gap-4 p-4 pt-0">
            <h1 className="text-2xl font-semibold">{sections[section].title}</h1>
            {section === 'overview' ? (
              /* Replace the registry block's layout placeholders with project widgets. */
              <div aria-hidden="true" className="flex flex-1 flex-col gap-4">
                <div className="grid auto-rows-min gap-4 md:grid-cols-3">
                  {[0, 1, 2].map((slot) => (
                    <div key={slot} className="bg-muted/50 aspect-video rounded-xl" />
                  ))}
                </div>
                <div className="bg-muted/50 min-h-64 flex-1 rounded-xl" />
              </div>
            ) : (
              <dl className="flex flex-col gap-1">
                <dt className="text-muted-foreground text-sm">Primary email</dt>
                <dd>{email}</dd>
              </dl>
            )}
          </div>
        </SidebarInset>
      </SidebarProvider>
    </TooltipProvider>
  );
}
