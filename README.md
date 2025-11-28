# DAPP
DAPP后端实战
# 执行步骤 
go mod init DAPP
go mod tidy
npm install @openzeppelin/contracts
## 安装 OpenZeppelin 依赖：
npm install @openzeppelin/contracts
## 使用 solc 生成 ABI 文件(solc window  需要下载  并配置环境变量后使用)：
solc --abi MyToken.sol -o build --overwrite --base-path . --include-path node_modules
## 使用 abigen 生成 Go 绑定文件：
abigen --abi build/MyToken.abi --pkg main --type MyToken --out MyToken.go

## 生成 Counter 合约的 Go 绑定文件(任务二)：
solc --abi Counter.sol -o build --overwrite --base-path . --include-path node_modules
abigen --abi build/Counter.abi --pkg main --type Counter --out Counter.go

# 运行所有go文件：
go run .\main.go .\Counter.go .\MyToken.go