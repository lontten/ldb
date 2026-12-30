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
        "## 测量规则",
        "",
        "- 数据库是 PostgreSQL。ldb、GORM、GORM generic、xorm 使用同一个 `DATABASE_URL`。",
        "- 连接池都是最大打开 20、空闲 10。",
        "- GORM 关闭默认事务。单行写入是单条语句；事务用例里四方都显式 Begin/Commit。",
        "- Insert、First、Update、Delete 按预置主键取模，First 执行 `b.N` 次。Update 只更新 age，GORM 用 Updates，不用 Save。",
        "- 列表查询是 `WHERE age = 12 ORDER BY id ASC LIMIT 20`，预置 5000 行。Select 用零值结构体，SelectNuller 用带指针和自定义时间类型的结构体。",
        "- Count 使用同一过滤条件 `WHERE age = 12`。",
        "- TxInsert10 / TxInsert100 是事务里循环单行 Insert，大小为 10 和 100。ldb 没有批量插入，四方都走同样的循环，不是 multi-value INSERT。",
        "- Join 是 users 与 user_profiles 的内连接，条件 `users.age = 12`，`ORDER BY users.id ASC LIMIT 20`。",
        "- TxReadUpdate 在一个事务里先按主键读取，再只更新 age。",
        "- 本页只比较上述用例，不代表未测的 MySQL、软删除、批量写入或其它查询。",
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
