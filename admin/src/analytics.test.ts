import {describe,expect,it} from "vitest";
import {audienceRangeError,formatAudienceDuration,hourHeatmap,periodRange,quotaProgress,sectionConsumption} from "./analytics";
describe("audience metrics",()=>{
 it("does not invent zero watch time for presence-only buckets",()=>{
  expect(hourHeatmap([{start:"2026-09-26T01:00:00Z",watched_seconds:null,unique_profiles:null,observed_peak_profiles:3}],"hours").every(c=>c.samples===0)).toBe(true);
 });
 it("compares complete hour ranges for recent periods",()=>{
  expect(periodRange("1",new Date("2026-09-26T01:35:00Z"))).toEqual({from:"2026-09-25T01:00:00.000Z",to:"2026-09-26T01:00:00.000Z"});
 });
 it("does not turn missing concurrency samples into zero spectators",()=>{
  expect(hourHeatmap([{start:"2026-09-26T01:00:00Z",watched_seconds:3600,unique_profiles:20,observed_peak_profiles:null}],"peak").every(c=>c.samples===0)).toBe(true);
 });
 it("attributes UTC dates to the correct Peru weekday and hour",()=>{
  const cells=hourHeatmap([{start:"2026-09-26T01:00:00Z",watched_seconds:3600,unique_profiles:20,observed_peak_profiles:8}],"hours");
  expect(cells.find(c=>c.day===5&&c.hour===20)?.value).toBe(1);
 });
 it("does not sum unique profiles to get consumption totals",()=>{
  expect(sectionConsumption([{content_type:"MOVIE",watched_seconds:120,unique_profiles:3},{content_type:"MOVIE",watched_seconds:180,unique_profiles:3}])).toEqual([{section:"Películas",seconds:300}]);
 });
 it("computes today from midnight in Peru even on the next UTC date",()=>{
  expect(periodRange("today",new Date("2026-09-26T01:00:00Z")).from).toBe("2026-09-25T05:00:00.000Z");
 });
 it("keeps today and 24 complete hours distinct across the Peru date boundary",()=>{
  const now=new Date("2026-10-04T01:03:00Z");
  expect(periodRange("today",now)).toEqual({from:"2026-10-03T05:00:00.000Z",to:"2026-10-04T01:03:00.000Z"});
  expect(periodRange("1",now)).toEqual({from:"2026-10-03T01:00:00.000Z",to:"2026-10-04T01:00:00.000Z"});
  expect(periodRange("1",new Date("2026-10-04T01:00:00Z")).to).toBe("2026-10-04T01:00:00.000Z");
 });
 it("rejects custom periods with reversed, future or overlong limits",()=>{
  const now=new Date("2026-10-04T01:03:00Z");
  expect(audienceRangeError({from:"2026-10-04T01:00:00Z",to:"2026-10-03T01:00:00Z"},now)).toContain("posterior");
  expect(audienceRangeError({from:"2026-10-03T01:00:00Z",to:"2026-10-05T01:00:00Z"},now)).toContain("futura");
  expect(audienceRangeError({from:"2026-08-01T01:00:00Z",to:"2026-10-04T01:00:00Z"},now)).toContain("31 días");
  expect(audienceRangeError(periodRange("1",now),now)).toBeNull();
 });
 it("shows short consumption as minutes instead of a misleading zero hours",()=>{
  expect(formatAudienceDuration(4)).toBe("menos de 1 min");
  expect(formatAudienceDuration(120)).toBe("2 min");
  expect(formatAudienceDuration(7200)).toBe("2 h");
 });
});
describe("commercial quotas",()=>{
 it("keeps reserved units distinct from delivered units",()=>{
  expect(quotaProgress({goal:400,confirmed:399,reserved:1})).toEqual({percent:99.75,remaining:1,available:0});
 });
 it("never shows an invalid percentage for hourly share sales",()=>{
  expect(quotaProgress({goal:0,confirmed:30,reserved:0}).percent).toBeNull();
 });
});
