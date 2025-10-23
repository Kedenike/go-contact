#!/bin/bash

go mod download
go install tool

# エラーでスクリプトを停止させない
set +e

result=$(gotestsum --format github-actions --junitfile test-report.xml -- -coverprofile=cover.out ./...)
resultStatus=$?

#  jqコマンドがあるかチェックして出力方法を分岐
if type "jq" > /dev/null 2>&1; then
    echo "$result" | jq -crRC --indent 2 '. as $raw | try fromjson catch $raw'
else
    echo "$result"
fi

# echo $resultStatus
exit $resultStatus
