import type * as React from 'react';
import { SearchIcon } from 'lucide-react';
import { Label } from '@/components/ui/label';
import { SidebarGroup, SidebarGroupContent, SidebarInput } from '@/components/ui/sidebar';

interface SearchFormProps extends Omit<React.ComponentProps<'form'>, 'onSubmit'> {
  value: string;
  onValueChange: (value: string) => void;
  placeholder?: string;
}

export function SearchForm({
  value,
  onValueChange,
  placeholder = 'Buscar planos...',
  ...props
}: SearchFormProps) {
  return (
    <form onSubmit={(event) => event.preventDefault()} {...props}>
      <SidebarGroup className="py-0">
        <SidebarGroupContent className="relative">
          <Label htmlFor="sidebar-search" className="sr-only">
            {placeholder}
          </Label>
          <SidebarInput
            id="sidebar-search"
            value={value}
            onChange={(event) => onValueChange(event.target.value)}
            placeholder={placeholder}
            className="pl-8"
          />
          <SearchIcon className="pointer-events-none absolute top-1/2 left-2 size-4 -translate-y-1/2 opacity-50 select-none" />
        </SidebarGroupContent>
      </SidebarGroup>
    </form>
  );
}
