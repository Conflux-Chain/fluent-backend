package api

import (
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/require"
)

func TestUserOperationCallDataSizeLimit(t *testing.T) {
	userOp := UserOperation{
		Sender:                        "0x" + strings.Repeat("11", 20),
		Nonce:                         "0x0",
		CallData:                      "0x" + strings.Repeat("ab", 4096),
		VerificationGasLimit:          "0x1",
		CallGasLimit:                  "0x1",
		PreVerificationGas:            "0x1",
		MaxFeePerGas:                  "0x1",
		MaxPriorityFeePerGas:          "0x1",
		Signature:                     "0x" + strings.Repeat("22", 65),
		Paymaster:                     "0x" + strings.Repeat("33", 20),
		PaymasterVerificationGasLimit: "0x1",
		PaymasterPostOpGasLimit:       "0x1",
		PaymasterData:                 "0x" + strings.Repeat("44", 97),
	}
	require.NoError(t, binding.Validator.ValidateStruct(&userOp))
	require.Len(t, userOp.ToPackedUserOperation().CallData, 4096)

	userOp.CallData += "00"
	require.ErrorContains(t, binding.Validator.ValidateStruct(&userOp), "CallData")
}
