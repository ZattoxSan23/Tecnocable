import { expect, it } from "vitest";
import { groupAdImages } from "./adImageGallery";

it("muestra un archivo una sola vez aunque tenga distintas publicaciones", () => {
  const images = groupAdImages([
    { id: "new", name: "Venta octubre", asset_id: "file1", asset_url: "/assets/a.jpg" },
    { id: "old", name: "Banner original", asset_id: "file1", asset_url: "/assets/a.jpg" },
    { id: "other", name: "Otra imagen", asset_id: "file2", asset_url: "/assets/b.gif" },
  ]);
  expect(images).toHaveLength(2);
  expect(images[0].materials.map(m => m.id)).toEqual(["new", "old"]);
});
it("busca por cualquier nombre asociado sin inventar duplicados", () => {
  const materials = [
    { id: "new", name: "Octubre", asset_id: "file1", asset_url: "/assets/a.jpg" },
    { id: "old", name: "Promoción de pollo", asset_id: "file1", asset_url: "/assets/a.jpg" },
  ];
  expect(groupAdImages(materials, "promocion pollo")).toHaveLength(0);
  const result = groupAdImages(materials, "PROMOCIÓN");
  expect(result).toHaveLength(1);
  expect(result[0].materials[0].id).toBe("old");
  expect(groupAdImages([{ id: "empty", name: "Sin archivo" }])).toEqual([]);
});
