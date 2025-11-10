package types

import (
    
)

func NewMsgBurn(creator string) *MsgBurn {
  return &MsgBurn{
		Creator: creator,
	}
}