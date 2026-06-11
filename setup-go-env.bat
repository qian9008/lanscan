@echo off
echo 设置Go环境变量...
echo.

REM 添加Go到当前会话的PATH
set PATH=%PATH%;C:\Program Files\Go\bin

REM 验证Go是否可用
echo 验证Go安装...
go version

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ✅ Go环境设置成功！
    echo 现在可以使用 go build 等命令了
) else (
    echo.
    echo ❌ Go环境设置失败
    echo 请确保Go已正确安装在 C:\Program Files\Go\
)

echo.
pause
