

deploy-and-run profile wh-id:
    databricks bundle deploy --profile {{profile}} --var "sql_warehouse_id={{wh-id}}"
    databricks bundle run echo-app-go --profile {{profile}} --var "sql_warehouse_id={{wh-id}}"

logs profile:
    databricks apps logs echo-app-go --profile {{profile}}
