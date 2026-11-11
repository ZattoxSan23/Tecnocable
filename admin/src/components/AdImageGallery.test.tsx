import { expect, it } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { AdImageTiles } from "./AdImageGallery";

it("la biblioteca presenta una miniatura por archivo y una acción para reutilizarlo", () => {
  const html = renderToStaticMarkup(<AdImageTiles images={[
    { key: "file", url: "/assets/banner.jpg", materials: [
      { id: "a", name: "Promoción octubre", asset_id: "file" },
      { id: "b", name: "Banner pollería", asset_id: "file" },
    ] },
  ]} onChoose={() => {}} />);
  expect(html.match(/<img /g)).toHaveLength(1);
  expect(html).toContain("Promoción octubre");
  expect(html).toContain("Banner pollería");
  expect(html).toContain("Usar esta imagen");
  expect(html).not.toContain("Duplicar");
});
