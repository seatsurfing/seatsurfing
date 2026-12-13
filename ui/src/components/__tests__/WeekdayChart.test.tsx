import { describe, it, expect, vi } from "vitest";
import { areWeekdayChartPropsEqual } from "../WeekdayChart";

vi.mock("chart.js", () => {
  class Chart {
    static register = vi.fn();
  }
  return {
    Chart,
    ArcElement: {},
    BarController: {},
    BarElement: {},
    CategoryScale: {},
    Legend: {},
    LinearScale: {},
    PieController: {},
    Tooltip: {},
  };
});

describe("areWeekdayChartPropsEqual", () => {
  const props = {
    data: [1, 2, 3],
    labels: ["a", "b", "c"],
    type: "bar" as const,
  };

  it("treats new arrays with the same content as equal", () => {
    expect(
      areWeekdayChartPropsEqual(props, {
        ...props,
        data: [...props.data],
        labels: [...props.labels],
      }),
    ).toBe(true);
  });

  it("detects changed data", () => {
    expect(
      areWeekdayChartPropsEqual(props, { ...props, data: [1, 2, 4] }),
    ).toBe(false);
    expect(areWeekdayChartPropsEqual(props, { ...props, data: [1, 2] })).toBe(
      false,
    );
  });

  it("detects changed labels", () => {
    expect(
      areWeekdayChartPropsEqual(props, { ...props, labels: ["a", "b", "d"] }),
    ).toBe(false);
  });

  it("detects changed type or height", () => {
    expect(areWeekdayChartPropsEqual(props, { ...props, type: "pie" })).toBe(
      false,
    );
    expect(areWeekdayChartPropsEqual(props, { ...props, height: 300 })).toBe(
      false,
    );
  });
});
