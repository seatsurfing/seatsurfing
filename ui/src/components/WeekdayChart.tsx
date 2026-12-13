import React, { useRef, useEffect, useState } from "react";
import {
  Chart,
  ArcElement,
  BarController,
  BarElement,
  CategoryScale,
  Legend,
  LinearScale,
  PieController,
  Tooltip,
} from "chart.js";
import Theme from "@/util/Theme";

Chart.register(
  ArcElement,
  BarController,
  BarElement,
  CategoryScale,
  Legend,
  LinearScale,
  PieController,
  Tooltip,
);

export type WeekdayChartType = "bar" | "pie";

const PIE_COLORS = [
  "#0d6efd",
  "#6610f2",
  "#d63384",
  "#fd7e14",
  "#ffc107",
  "#198754",
  "#20c997",
];

interface WeekdayChartProps {
  data: number[];
  labels: string[];
  type?: WeekdayChartType;
  height?: number;
}

const WeekdayChart: React.FC<WeekdayChartProps> = ({
  data,
  labels,
  type = "bar",
  height = 200,
}) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const chartRef = useRef<Chart | null>(null);
  const [theme, setTheme] = useState(Theme.getEffective());

  useEffect(() => {
    const onThemeChange = () => setTheme(Theme.getEffective());
    window.addEventListener(Theme.CHANGE_EVENT, onThemeChange);
    return () => window.removeEventListener(Theme.CHANGE_EVENT, onThemeChange);
  }, []);

  useEffect(() => {
    if (!canvasRef.current) return;
    const styles = getComputedStyle(document.documentElement);
    const textColor = styles.getPropertyValue("--bs-secondary-color");
    const gridColor = styles.getPropertyValue("--bs-border-color-translucent");
    if (chartRef.current) {
      chartRef.current.destroy();
    }
    if (type === "pie") {
      chartRef.current = new Chart(canvasRef.current, {
        type: "pie",
        data: {
          labels,
          datasets: [
            {
              data,
              backgroundColor: PIE_COLORS,
              borderColor: styles.getPropertyValue("--bs-body-bg"),
            },
          ],
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          events: [],
          plugins: {
            legend: {
              position: "right",
              labels: {
                color: textColor,
                generateLabels: (chart) =>
                  Chart.overrides.pie.plugins.legend.labels
                    .generateLabels(chart)
                    .map((item) => ({
                      ...item,
                      text: `${item.text}: ${data[item.index ?? 0] ?? 0}`,
                    })),
              },
            },
            tooltip: { enabled: false },
          },
        },
      });
    } else {
      chartRef.current = new Chart(canvasRef.current, {
        type: "bar",
        data: {
          labels,
          datasets: [
            {
              data,
              backgroundColor: "#0d6efd",
              borderRadius: 3,
            },
          ],
        },
        options: {
          responsive: true,
          maintainAspectRatio: false,
          events: [],
          plugins: {
            legend: { display: false },
            tooltip: { enabled: false },
          },
          scales: {
            x: {
              ticks: { color: textColor },
              grid: { color: gridColor },
            },
            y: {
              beginAtZero: true,
              ticks: { stepSize: 1, color: textColor },
              grid: { color: gridColor },
            },
          },
        },
      });
    }
    return () => {
      chartRef.current?.destroy();
    };
  }, [data, labels, type, theme]);

  return (
    <div style={{ height: `${height}px` }}>
      <canvas ref={canvasRef} />
    </div>
  );
};

const arraysEqual = <T,>(a: T[], b: T[]): boolean =>
  a.length === b.length && a.every((value, i) => value === b[i]);

// Callers typically build data and labels with .map() on every render, so
// compare them by content: otherwise any state change in the parent page would
// destroy and re-animate every chart on it.
export const areWeekdayChartPropsEqual = (
  prev: WeekdayChartProps,
  next: WeekdayChartProps,
): boolean =>
  prev.type === next.type &&
  prev.height === next.height &&
  arraysEqual(prev.data, next.data) &&
  arraysEqual(prev.labels, next.labels);

export default React.memo(WeekdayChart, areWeekdayChartPropsEqual);
