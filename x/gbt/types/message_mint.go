package types

import (
    
)

func NewMsgMint(creator string) *MsgMint {
  return &MsgMint{
		Creator: creator,
	}
}