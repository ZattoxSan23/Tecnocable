import type { ReactNode } from "react";

// A sale's image editor owns one material. Switching materials belongs to the
// workspace, where the draft guard and material identity are updated together.
export function AdMaterialLibrary({
  embedded,
  children,
}: {
  embedded: boolean;
  children: () => ReactNode;
}) {
  return embedded ? null : children();
}
