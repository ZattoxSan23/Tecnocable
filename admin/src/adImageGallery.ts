import { searchText } from "./search";

export type AdImage = { id: string; name: string; asset_id?: string; asset_url?: string; alt_text?: string };
export type AdImageGroup = { key: string; url: string; materials: AdImage[] };

export function groupAdImages(materials: AdImage[], query = ""): AdImageGroup[] {
  const groups = new Map<string, AdImageGroup>();
  const needle = searchText(query);
  for (const material of materials) {
    if (!material.asset_url) continue;
    const key = material.asset_id || material.asset_url;
    let group = groups.get(key);
    if (!group) { group = { key, url: material.asset_url, materials: [] }; groups.set(key, group); }
    group.materials.push(material);
  }
  return [...groups.values()].flatMap(group => {
    if (!needle) return [group];
    const matches = group.materials.filter(m => searchText(m.name).includes(needle));
    return matches.length ? [{ ...group, materials: [...matches, ...group.materials.filter(m => !matches.includes(m))] }] : [];
  });
}
