package service

import (
	"math/big"
	"testing"

	"github.com/Conflux-Chain/fluent-backend/contract"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/mcuadros/go-defaults"
	"github.com/stretchr/testify/require"
)

const gDrip = 1_000_000_000

func TestPaymasterConfigGasDefaults(t *testing.T) {
	var config PaymasterConfig
	defaults.SetDefaults(&config)

	require.Equal(t, int64(120000), config.MaxPreVerificationGas)
	require.Equal(t, int64(150000), config.MaxVerificationGasLimit)
	require.Equal(t, int64(300000), config.MaxCallGasLimit)
	require.Equal(t, int64(60000), config.MaxPaymasterVerificationGasLimit)
	require.Equal(t, int64(10000), config.MaxPaymasterPostOpGasLimit)
	require.Equal(t, int64(40*gDrip), config.MaxFeePerGas)
	require.Equal(t, int64(5*gDrip), config.MaxPriorityFeePerGas)
}

func TestPaymasterValidateGasLimits(t *testing.T) {
	paymaster := newTestVerifyingPaymaster()
	defaults.SetDefaults(&paymaster.inner.config)
	userOp := newTestUserOp(paymaster)
	resetTestUserOpGasLimits(&userOp)
	require.NoError(t, paymaster.inner.validateGas(&userOp))

	for _, test := range []struct {
		name  string
		set   func()
		field string
	}{
		{"preVerificationGas", func() { userOp.PreVerificationGas = big.NewInt(120001) }, "preVerificationGas"},
		{"verificationGasLimit", func() { userOp.SetAccountGasLimits(big.NewInt(150001), big.NewInt(300000)) }, "verificationGasLimit"},
		{"callGasLimit", func() { userOp.SetAccountGasLimits(big.NewInt(150000), big.NewInt(300001)) }, "callGasLimit"},
		{"paymasterVerificationGasLimit", func() { userOp.SetPaymasterGasLimits(big.NewInt(60001), big.NewInt(10000)) }, "paymasterVerificationGasLimit"},
		{"paymasterPostOpGasLimit", func() { userOp.SetPaymasterGasLimits(big.NewInt(60000), big.NewInt(10001)) }, "paymasterPostOpGasLimit"},
		{"maxFeePerGas", func() { userOp.SetGasFees(big.NewInt(5*gDrip), big.NewInt(40*gDrip+1)) }, "maxFeePerGas"},
		{"maxPriorityFeePerGas", func() { userOp.SetGasFees(big.NewInt(5*gDrip+1), big.NewInt(40*gDrip)) }, "maxPriorityFeePerGas"},
	} {
		t.Run(test.name, func(t *testing.T) {
			resetTestUserOpGasLimits(&userOp)
			test.set()
			require.ErrorContains(t, paymaster.inner.validateGas(&userOp), test.field)
		})
	}
}

func TestPaymasterValidateGasLimits7702(t *testing.T) {
	paymaster := newTestVerifyingPaymaster()
	defaults.SetDefaults(&paymaster.inner.config)
	userOp := newTestUserOp(paymaster)
	userOp.InitCode = hexutil.MustDecode(initCode7702Marker)
	userOp.PreVerificationGas = big.NewInt(83129)
	require.NoError(t, paymaster.inner.validateGas(&userOp))

	userOp.PreVerificationGas = big.NewInt(120001)
	require.ErrorContains(t, paymaster.inner.validateGas(&userOp), "preVerificationGas")
}

func TestPaymasterValidateGasLimitsZeroDisablesChecks(t *testing.T) {
	paymaster := newTestVerifyingPaymaster()
	paymaster.inner.config = PaymasterConfig{}
	userOp := newTestUserOp(paymaster)
	userOp.PreVerificationGas = big.NewInt(1_000_000)
	userOp.SetAccountGasLimits(big.NewInt(1_000_000), big.NewInt(1_000_000))
	userOp.SetPaymasterGasLimits(big.NewInt(1_000_000), big.NewInt(1_000_000))
	userOp.SetGasFees(big.NewInt(1_000_000*gDrip), big.NewInt(1_000_000*gDrip))
	require.NoError(t, paymaster.inner.validateGas(&userOp))

	userOp.InitCode = hexutil.MustDecode(initCode7702Marker)
	require.NoError(t, paymaster.inner.validateGas(&userOp))
}

func TestPaymasterValidateGasLimitsNegativeDisablesChecks(t *testing.T) {
	paymaster := newTestVerifyingPaymaster()
	paymaster.inner.config = PaymasterConfig{
		MaxPreVerificationGas:            -1,
		MaxVerificationGasLimit:          -1,
		MaxCallGasLimit:                  -1,
		MaxPaymasterVerificationGasLimit: -1,
		MaxPaymasterPostOpGasLimit:       -1,
		MaxFeePerGas:                     -1,
		MaxPriorityFeePerGas:             -1,
	}
	userOp := newTestUserOp(paymaster)
	userOp.PreVerificationGas = big.NewInt(1_000_000)
	userOp.SetAccountGasLimits(big.NewInt(1_000_000), big.NewInt(1_000_000))
	userOp.SetPaymasterGasLimits(big.NewInt(1_000_000), big.NewInt(1_000_000))
	userOp.SetGasFees(big.NewInt(1_000_000*gDrip), big.NewInt(1_000_000*gDrip))
	require.NoError(t, paymaster.inner.validateGas(&userOp))
}

func resetTestUserOpGasLimits(userOp *contract.PackedUserOperation) {
	userOp.PreVerificationGas = big.NewInt(120000)
	userOp.SetAccountGasLimits(big.NewInt(150000), big.NewInt(300000))
	userOp.SetPaymasterGasLimits(big.NewInt(60000), big.NewInt(10000))
	userOp.SetGasFees(big.NewInt(5*gDrip), big.NewInt(40*gDrip))
}
