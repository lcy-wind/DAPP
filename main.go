package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

type BaseInfo struct {
	client      *ethclient.Client
	chainId     *big.Int
	privateKey  *ecdsa.PrivateKey
	fromAddress common.Address
}

var baseInfo BaseInfo

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/160ecb30cea143bdb503ce361efbabe2")
	if err != nil {
		fmt.Printf("获取地址失败 %s\n", err)
	}
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		fmt.Printf("获取链ID失败 %s\n", err)
	}
	fmt.Printf("链Id 为 %s\n", chainId)
	baseInfo.client = client
	baseInfo.chainId = chainId
	defer client.Close()
	commonParam()
	// 任务一
	// task1()
	// 发送ERC20代币
	// sendERC20()
	// 任务二
	task2()

}

func task2() {
	// 获取合约地址
	contractAddress := common.HexToAddress("0xfEEb8308e10EBFe521e374C186B14db21f89b3aB")
	// 获取签名
	auth, err := bind.NewKeyedTransactorWithChainID(baseInfo.privateKey, baseInfo.chainId)
	if err != nil {
		fmt.Printf("获取签名失败 %s\n", err)
	}
	// 创建实例
	counter, err := NewCounter(contractAddress, baseInfo.client)
	if err != nil {
		fmt.Printf("创建合约实例失败 %s\n", err)
	}
	count, err := counter.GetCount(nil)
	if err != nil {
		fmt.Printf("获取计数失败 %s\n", err)
	}
	fmt.Printf("当前计数为 %s\n", count)

	tx, err := counter.CountAdd(auth)
	if err != nil {
		fmt.Printf("增加计数失败 %s\n", err)
	}
	fmt.Printf("交易哈希为 %s", tx.Hash().Hex())
}

// 发送代币金额 ERC20代币
func sendERC20() {
	client := baseInfo.client
	// 合约地址
	contractAddress := common.HexToAddress("0x7802bC7867302C011acFa20577E8A8D0ae0Fe2D9")
	toAddress := common.HexToAddress("0x36FF97909008a6412b58EEf7c2CD432176BEB5e1")
	// 获取签名
	auth, err := bind.NewKeyedTransactorWithChainID(baseInfo.privateKey, baseInfo.chainId)
	if err != nil {
		fmt.Printf("获取签名失败 %s\n", err)
	}
	// 创建合约实例
	myToken, err := NewMyToken(contractAddress, client)

	amount := big.NewInt(0).Mul(big.NewInt(1), big.NewInt(1e14))

	tx, err := myToken.Transfer(auth, toAddress, amount)
	if err != nil {
		fmt.Printf("发送失败 %s\n", err)
	}
	value, err := myToken.BalanceOf(nil, auth.From)
	if err != nil {
		fmt.Printf("获取余额失败 %s\n", err)
	}
	// 睡眠3s
	time.Sleep(15 * time.Second)
	fmt.Printf("交易成功 哈希值 %s\n", tx.Hash().Hex())
	fmt.Printf("从 %s 到 %s 转了 %s \n", auth.From, toAddress, amount)
	fmt.Printf("转出账户余额为 %s", value)

}

func commonParam() {
	// 获取私钥
	privateKey, err := crypto.HexToECDSA("485d31d9ca06daf1b53dc23ab8087ebe3b7a622ed9a0457d8bab3825ded3d55f")
	if err != nil {
		fmt.Printf("获取私钥失败 %s\n", err)
	}
	publicKey := privateKey.Public()
	pubilcECDSA := publicKey.(*ecdsa.PublicKey)
	// 生成地址
	fromAddress := crypto.PubkeyToAddress(*pubilcECDSA)
	fmt.Printf("地址为 %s\n", fromAddress)
	baseInfo.privateKey = privateKey
	baseInfo.fromAddress = fromAddress

}

func task1() {
	client := baseInfo.client

	nonce, err := client.PendingNonceAt(context.Background(), baseInfo.fromAddress)
	if err != nil {
		fmt.Printf("获取nonce失败 %s\n", err)
	}

	toAddress := common.HexToAddress("0x36FF97909008a6412b58EEf7c2CD432176BEB5e1")

	amount := big.NewInt(0).Mul(big.NewInt(1), big.NewInt(1e14))
	gasLimit := uint64(21000)

	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		fmt.Printf("获取gasPrice失败 %s\n", err)
	}
	// 创建交易
	tx := types.NewTransaction(nonce, toAddress, amount, gasLimit, gasPrice, nil)
	// 签名
	singnTx, err := types.SignTx(tx, types.NewEIP155Signer(baseInfo.chainId), baseInfo.privateKey)
	if err != nil {
		fmt.Printf("签名失败 %s\n", err)
	}
	sendErr := client.SendTransaction(context.Background(), singnTx)
	if sendErr != nil {
		fmt.Printf("发送失败 %s\n", err)
	}
	fmt.Printf("发送成功 %s\n", singnTx.Hash().Hex())

}
