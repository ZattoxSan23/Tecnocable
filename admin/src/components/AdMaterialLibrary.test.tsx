import { expect, it, vi } from "vitest";
import { renderToStaticMarkup } from "react-dom/server";
import { AdMaterialLibrary } from "./AdMaterialLibrary";
it("embedded material editor cannot render or invoke another material library", () => {
  const library = vi.fn(() => <button>Editar otro material</button>);
  expect(
    renderToStaticMarkup(
      <AdMaterialLibrary embedded>{library}</AdMaterialLibrary>,
    ),
  ).toBe("");
  expect(library).not.toHaveBeenCalled();
});
it("standalone material management retains its edit and duplicate actions", () => {
  const html = renderToStaticMarkup(
    <AdMaterialLibrary embedded={false}>
      {() => (
        <>
          <button>Editar</button>
          <button>Duplicar</button>
        </>
      )}
    </AdMaterialLibrary>,
  );
  expect(html).toContain("Editar");
  expect(html).toContain("Duplicar");
});
