import json
import base64
import pandas as pd
from typing import Dict, Any, List
import os

def extract_cdm_info_from_file(json_file_path: str) -> List[Dict[str, Any]]:
    """
    从JSON文件中提取CDM作业信息
    """
    try:
        with open(json_file_path, 'r', encoding='utf-8') as file:
            data = json.load(file)
    except Exception as e:
        print(f"读取JSON文件失败: {e}")
        return []
    
    # 判断是单个作业还是作业列表
    if isinstance(data, list):
        jobs = data
    else:
        jobs = [data]
    
    results = []
    
    for job in jobs:
        try:
            result = extract_single_job_info(job)
            results.append(result)
        except Exception as e:
            print(f"处理作业 {job.get('name', '未知')} 时出错: {e}")
            continue
    
    return results

def extract_single_job_info(job_data: Dict[str, Any]) -> Dict[str, Any]:
    """
    提取单个作业的信息
    """
    result = {
        "作业名称": job_data.get("name", ""),
        "作业类型": job_data.get("job_type", "")
    }
    
    # 1. 源表-目的表
    from_config = job_data.get("from-config-values", {}).get("configs", [])
    to_config = job_data.get("to-config-values", {}).get("configs", [])
    
    source_schema = ""
    source_table = ""
    target_database = ""
    target_table = ""
    
    # 提取源表信息
    for config in from_config:
        if config.get("name") == "fromJobConfig":
            for input_item in config.get("inputs", []):
                if input_item.get("name") == "fromJobConfig.schemaName":
                    source_schema = input_item.get("value", "")
                elif input_item.get("name") == "fromJobConfig.tableName":
                    source_table = input_item.get("value", "")
    
    # 提取目标表信息
    for config in to_config:
        if config.get("name") == "toJobConfig":
            for input_item in config.get("inputs", []):
                if input_item.get("name") == "toJobConfig.database":
                    target_database = input_item.get("value", "")
                elif input_item.get("name") == "toJobConfig.table":
                    target_table = input_item.get("value", "")
    
    result["源表"] = f"{source_schema}.{source_table}" if source_schema and source_table else ""
    result["目的表"] = f"{target_database}.{target_table}" if target_database and target_table else ""
    
    # 2. 是否是分区表
    partition_column = ""
    for config in from_config:
        if config.get("name") == "fromJobConfig":
            for input_item in config.get("inputs", []):
                if input_item.get("name") == "fromJobConfig.partitionColumn":
                    partition_column = input_item.get("value", "")
    
    result["是否是分区表"] = "是" if partition_column and partition_column != "" else "否"
    result["分区字段"] = partition_column
    
    # 3. 连接信息
    result["源端连接"] = job_data.get("from-link-name", "")
    result["目标端连接"] = job_data.get("to-link-name", "")
    
    # 4. 是否是DLI
    result["是否是DLI"] = "是" if job_data.get("to-connector-name") == "dli-connector" else "否"
    
    # 5. 同步方式
    should_clear_table = "false"
    incr_migration = "false"
    
    for config in to_config:
        if config.get("name") == "toJobConfig":
            for input_item in config.get("inputs", []):
                if input_item.get("name") == "toJobConfig.shouldClearTable":
                    should_clear_table = input_item.get("value", "false")
    
    for config in from_config:
        if config.get("name") == "fromJobConfig":
            for input_item in config.get("inputs", []):
                if input_item.get("name") == "fromJobConfig.incrMigration":
                    incr_migration = input_item.get("value", "false")
    
    if incr_migration.lower() == "true":
        result["同步方式"] = "增量同步"
    elif should_clear_table.lower() == "true":
        result["同步方式"] = "覆盖同步"
    else:
        result["同步方式"] = "追加同步"
    
    # 额外信息：队列信息
    queue_name = ""
    for config in to_config:
        if config.get("name") == "toJobConfig":
            for input_item in config.get("inputs", []):
                if input_item.get("name") == "toJobConfig.queue":
                    queue_name = input_item.get("value", "")
    
    result["队列"] = queue_name
    
    return result

def save_to_excel(results: List[Dict[str, Any]], output_file: str):
    """
    将结果保存到Excel文件
    """
    if not results:
        print("没有数据可保存")
        return
    
    # 创建DataFrame
    df = pd.DataFrame(results)
    
    # 定义列的顺序
    columns_order = [
        "作业名称", "作业类型", "源表", "目的表", "是否是分区表", 
        "分区字段", "源端连接", "目标端连接", "是否是DLI", 
        "同步方式", "队列"
    ]
    
    # 只保留存在的列
    existing_columns = [col for col in columns_order if col in df.columns]
    df = df[existing_columns]
    
    try:
        # 保存到Excel
        df.to_excel(output_file, index=False, engine='openpyxl')
        print(f"结果已保存到: {output_file}")
        print(f"共处理 {len(results)} 个作业")
        
        # 显示统计信息
        print("\n=== 统计信息 ===")
        print(f"DLI作业数量: {len([r for r in results if r.get('是否是DLI') == '是'])}")
        print(f"分区表数量: {len([r for r in results if r.get('是否是分区表') == '是'])}")
        print(f"同步方式统计:")
        sync_modes = {}
        for r in results:
            mode = r.get('同步方式', '未知')
            sync_modes[mode] = sync_modes.get(mode, 0) + 1
        for mode, count in sync_modes.items():
            print(f"  {mode}: {count}")
            
    except Exception as e:
        print(f"保存Excel文件失败: {e}")

def process_directory(directory_path: str, output_file: str):
    """
    处理目录下的所有JSON文件
    """
    all_results = []
    
    if not os.path.exists(directory_path):
        print(f"目录不存在: {directory_path}")
        return
    
    for filename in os.listdir(directory_path):
        if filename.endswith('.json'):
            file_path = os.path.join(directory_path, filename)
            print(f"处理文件: {filename}")
            results = extract_cdm_info_from_file(file_path)
            all_results.extend(results)
    
    if all_results:
        save_to_excel(all_results, output_file)
    else:
        print("没有找到有效的CDM作业配置")

def main():
    """
    主函数 - 提供两种使用方式
    """
    import argparse
    
    parser = argparse.ArgumentParser(description='提取CDM作业配置信息并保存到Excel')
    parser.add_argument('--input', '-i', help='输入JSON文件路径或包含JSON文件的目录')
    parser.add_argument('--output', '-o', default='cdm_jobs_analysis.xlsx', help='输出Excel文件路径')
    
    args = parser.parse_args()
    
    if not args.input:
        # 如果没有命令行参数，提示用户输入
        input_path = input("请输入JSON文件路径或目录路径: ").strip()
        output_path = input("请输入输出Excel文件路径 (默认: cdm_jobs_analysis.xlsx): ").strip()
        if not output_path:
            output_path = 'cdm_jobs_analysis.xlsx'
    else:
        input_path = args.input
        output_path = args.output
    
    if os.path.isfile(input_path):
        # 处理单个文件
        results = extract_cdm_info_from_file(input_path)
        save_to_excel(results, output_path)
    elif os.path.isdir(input_path):
        # 处理目录
        process_directory(input_path, output_path)
    else:
        print(f"输入路径不存在: {input_path}")

if __name__ == "__main__":
    main()