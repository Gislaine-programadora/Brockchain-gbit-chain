package types

import (
    
)

func NewMsgTransfer(creator string) *MsgTransfer {
  return &MsgTransfer{
		Creator: creator,
	}
}