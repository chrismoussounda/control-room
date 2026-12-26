import { AppControls } from "@/components/layout/app-controls";
import { usePageFrame } from "@/hooks/use-page-frame";

// On a phone the header keeps what is used all the time; the rest waits at the foot of the page.
export function AppFooter() {
  const { footer } = usePageFrame();
  if (!footer) return null;

  return (
    <footer className="mt-8 flex items-center justify-between gap-x-4 border-t border-rule px-4 py-2">
      <AppControls />
    </footer>
  );
}
