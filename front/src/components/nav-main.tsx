import { SquaresFourIcon, UserCircleIcon } from '@phosphor-icons/react';
import {
  SidebarGroup,
  SidebarGroupLabel,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from '@/components/ui/sidebar';

export const sections = {
  overview: { title: 'Overview', url: '/dashboard/', icon: SquaresFourIcon },
  profile: { title: 'Profile', url: '/dashboard/profile/', icon: UserCircleIcon },
};
export type Section = keyof typeof sections;

export function NavMain({ section }: { section: Section }) {
  return (
    <SidebarGroup>
      <SidebarGroupLabel>Workspace</SidebarGroupLabel>
      <SidebarMenu>
        {Object.entries(sections).map(([key, item]) => (
          <SidebarMenuItem key={key}>
            <SidebarMenuButton
              isActive={section === key}
              tooltip={item.title}
              render={
                <a
                  aria-label={item.title}
                  href={item.url}
                  aria-current={section === key ? 'page' : undefined}
                />
              }
            >
              <item.icon />
              <span>{item.title}</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        ))}
      </SidebarMenu>
    </SidebarGroup>
  );
}
