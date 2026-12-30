#!/usr/bin/env python3
"""Build a standalone README for the benchmark-results branch."""
import datetime
import os
import sys


def get_project_root():
    script_dir = os.path.dirname(os.path.abspath(__file__))
    return os.path.dirname(script_dir)


def build_results_readme():
    project_root = get_project_root()
    current_utc_time = datetime.datetime.now(datetime.timezone.utc).strftime(
        "%Y-%m-%d %H:%M:%S UTC"
    )
    summary_path = os.path.join(project_root, "benchmark_summary.md")
    try:
        with open(summary_path, "r", encoding="utf-8") as f:
            summary = f.read().strip()
    except FileNotFoundError:
        print(f"错误：未找到 {summary_path}")
        sys.exit(1)
    except OSError as e:
        print(f"错误：读取 benchmark_summary.md 失败: {e}")
        sys.exit(1)

    if not summary:
        print("错误：benchmark_summary.md 为空")
        sys.exit(1)

    lines = [
        "# ldb 基准测试结果",
        "",
        f"测试时间: {current_utc_time}",
        "",
        "> 说明：数值越低性能越好，±表示波动范围",
        "",
        summary,
        "",
    ]
    return "\n".join(lines)


def main():
    project_root = get_project_root()
    out_path = os.path.join(project_root, "benchmark_results_page.md")
    content = build_results_readme()
    try:
        with open(out_path, "w", encoding="utf-8") as f:
            f.write(content)
    except OSError as e:
        print(f"错误：写入 {out_path} 失败: {e}")
        sys.exit(1)
    print(f"结果页已生成: {out_path}")


if __name__ == "__main__":
    main()
