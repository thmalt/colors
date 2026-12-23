@echo off
setlocal

set "ALL="
set "LUT="
set "FW="
set "NOFMT="
set "NOEMBED="

:parse
if "%~1"=="" goto done

if /i "%~1"=="ALL" set "ALL=1"
if /i "%~1"=="LUT" set "LUT=1"
if /i "%~1"=="FW"  set "FW=1"
if /i "%~1"=="NOFMT"  set "NOFMT=1"
if /i "%~1"=="NOEMBED"  set "NOEMBED=1"

shift
goto parse

:done
go generate ./gen

endlocal
