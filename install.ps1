<#
.SYNOPSIS
    Install script for tetrapod
.DESCRIPTION
    This script installs a given tetrapod binary in the %USERPROFILE%\.pod folder
    (it creates this folder if it doesn't already exist)
.PARAMETER ExePath
    The path to the exe file to be installed. This can be an
    absolute or relative path.
.EXAMPLE
    C:\>powershell -executionpolicy unrestricted -file ".\install.ps1" "-ExePath" "C:\Users\myuser\Downloads\pod.exe"
    Above is an example of how to run the install script from a cmd.exe window
    using the powershell command.
#>

param (
   [Parameter(Mandatory=$true)][string]$ExePath
)

$APP_NAME = "pod"
$EXE_NAME = "$APP_NAME.exe"
$APP_DIR = ".$APP_NAME"
$FULL_APP_DIR_PATH = (Join-Path $env:USERPROFILE $APP_DIR)

# Create the app directory if it doesn't already exist
"Create the app directory if it doesn't already exist"
New-Item -ItemType Directory -Force -Path $FULL_APP_DIR_PATH
# Move the exe into the app directory
"Move the exe into the app directory"
Move-Item -Path $ExePath -Destination "$FULL_APP_DIR_PATH\$EXE_NAME" -force

# Ask for permission to set execution policy
$Title = "Set execution policy for tab completions"
$Prompt = "This script can also add tab-completions for powershell, but it needs
to set the execution policy to unrestricted to do it (see https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_execution_policies?view=powershell-7.4#long-description).
It can also install the exe without adding tab-completions. Install with completions? (Yes/No)"
$Choices = [System.Management.Automation.Host.ChoiceDescription[]] @("&Yes", "&No")
$Default = 1

# Prompt for the choice
$Choice = $host.UI.PromptForChoice($Title, $Prompt, $Choices, $Default)

# Action based on the choice
switch($Choice)
{
    0 {
        # Generate the completions script for powershell
        "Generate the completions script for powershell"
        & ("$FULL_APP_DIR_PATH\$EXE_NAME") completion powershell > $PROFILE
        # Run the completions script to enable completions
        "Enabling completions"
        Set-ExecutionPolicy -Scope CurrentUser unrestricted
        Set-PSReadlineKeyHandler -Key Tab -Function Complete
    }
}

# Update the in-process PATH value.
$env:Path += ";$FULL_APP_DIR_PATH"

"Adding app to path"
# Get the unexpanded value of the machine-level PATH environment variable 
# from the registry.
$registryItem = 'Registry::HKEY_LOCAL_MACHINE\System\CurrentControlSet\Control\Session Manager\Environment'
$oldPath = (Get-Item $registryItem).GetValue('Path', $null, 'DoNotExpandEnvironmentNames')
$newPath = "$FULL_APP_DIR_PATH;$oldPath"

Set-ItemProperty -Path $registryItem -Name PATH -Value $newPath

# Broadcast path change as a consequence of [Environment]::SetEnvironmentVariable().
[string] $tempEnvVarName = New-Guid
[Environment]::SetEnvironmentVariable($tempEnvVarName, 'temp', 'User')
[Environment]::SetEnvironmentVariable($tempEnvVarName, $null, 'User')
# Start a new shell with the updated path, so the user can start using the app
powershell