package nft

import (
	"fmt"
	"strconv"

	"github.com/imfact-labs/currency-model/common"
	"github.com/imfact-labs/currency-model/operation/extras"
	"github.com/imfact-labs/currency-model/types"
	"github.com/imfact-labs/mitum2/base"
	"github.com/imfact-labs/mitum2/util"
	"github.com/imfact-labs/mitum2/util/hint"
	"github.com/imfact-labs/mitum2/util/valuehash"
	"github.com/imfact-labs/nft-model/operation/processor"
	"github.com/pkg/errors"
)

var MaxApproveItems = 100

var (
	ApproveFactHint = hint.MustNewHint("mitum-nft-approve-operation-fact-v0.0.1")
	ApproveHint     = hint.MustNewHint("mitum-nft-approve-operation-v0.0.1")
)

type ApproveFact struct {
	base.BaseFact
	sender   base.Address
	items    []ApproveItem
	currency types.CurrencyID
}

func NewApproveFact(
	token []byte,
	sender base.Address,
	items []ApproveItem,
	currency types.CurrencyID,
) ApproveFact {
	bf := base.NewBaseFact(ApproveFactHint, token)
	fact := ApproveFact{
		BaseFact: bf,
		sender:   sender,
		items:    items,
		currency: currency,
	}

	fact.SetHash(fact.GenerateHash())

	return fact
}

func (fact ApproveFact) IsValid(b []byte) error {
	if err := fact.BaseHinter.IsValid(nil); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	if n := len(fact.items); n < 1 {
		return common.ErrFactInvalid.Wrap(common.ErrArrayLen.Wrap(errors.Errorf("empty items")))
	} else if n > int(MaxApproveItems) {
		return common.ErrFactInvalid.Wrap(
			common.ErrArrayLen.Wrap(errors.Errorf("items, %d over max, %d", n, MaxApproveItems)))
	}

	if err := util.CheckIsValiders(nil, false, fact.sender, fact.currency); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}

	founds := map[string]struct{}{}
	for _, item := range fact.items {
		if err := item.IsValid(nil); err != nil {
			return common.ErrFactInvalid.Wrap(err)
		}

		if fact.sender.Equal(item.contract) {
			return common.ErrFactInvalid.Wrap(
				common.ErrSelfTarget.Wrap(errors.Errorf("sender %v is same with contract account", fact.sender)))
		}

		n := strconv.FormatUint(item.NFTIdx(), 10)

		if _, found := founds[item.contract.String()+"-"+n]; found {
			return common.ErrFactInvalid.Wrap(common.ErrDupVal.Wrap(errors.Errorf("nft idx %v in contract account %v", item.NFTIdx(), item.contract)))
		}

		founds[n] = struct{}{}
	}

	if err := common.IsValidOperationFact(fact, b); err != nil {
		return common.ErrFactInvalid.Wrap(err)
	}
	return nil
}

func (fact ApproveFact) Hash() util.Hash {
	return fact.BaseFact.Hash()
}

func (fact ApproveFact) GenerateHash() util.Hash {
	return valuehash.NewSHA256(fact.Bytes())
}

func (fact ApproveFact) Bytes() []byte {
	is := make([][]byte, len(fact.items))

	for i, item := range fact.items {
		is[i] = item.Bytes()
	}

	return util.ConcatBytesSlice(
		fact.Token(),
		fact.sender.Bytes(),
		fact.currency.Bytes(),
		util.ConcatBytesSlice(is...),
	)
}

func (fact ApproveFact) Token() base.Token {
	return fact.BaseFact.Token()
}

func (fact ApproveFact) Sender() base.Address {
	return fact.sender
}

func (fact ApproveFact) Items() []ApproveItem {
	return fact.items
}

func (fact ApproveFact) Currency() types.CurrencyID {
	return fact.currency
}

func (fact ApproveFact) Addresses() ([]base.Address, error) {
	as := make([]base.Address, len(fact.items)+1)

	for i := range fact.items {
		as[i] = fact.items[i].Approved()
	}
	as[len(fact.items)] = fact.sender

	return as, nil
}

func (fact ApproveFact) FeeBase() (types.CurrencyID, int, int, bool) {
	return fact.Currency(), len(fact.items), len(fact.Bytes()), extras.HasItem
}

func (fact ApproveFact) FeePayer() base.Address {
	return fact.sender
}

func (fact ApproveFact) FactUser() base.Address {
	return fact.sender
}

func (fact ApproveFact) Signer() base.Address {
	return fact.sender
}

func (fact ApproveFact) ActiveContract() []base.Address {
	var arr []base.Address
	for i := range fact.items {
		arr = append(arr, fact.items[i].contract)
	}
	return arr
}

func (fact ApproveFact) DupKey() (map[types.DuplicationKeyType][]string, error) {
	r := make(map[types.DuplicationKeyType][]string)
	dupSet := make(map[string]struct{}, len(fact.items))
	for _, item := range fact.items {
		r[processor.DuplicationTypeContractNFT] = append(
			r[processor.DuplicationTypeContractNFT], fmt.Sprintf("%s:%v", item.contract.String(), item.nftIdx))
		key := item.approved.String()
		_, found := dupSet[key]
		if !found {
			r[extras.DuplicationKeyTypeNewAddress] = append(
				r[extras.DuplicationKeyTypeNewAddress],
				key,
			)
			dupSet[key] = struct{}{}
		}
	}

	return r, nil
}

type Approve struct {
	extras.ExtendedOperation
}

func (op Approve) DupKey() (map[types.DuplicationKeyType][]string, error) {
	r := make(map[types.DuplicationKeyType][]string)

	if err := extras.AddOperationFeePayerDupKeys(r, op); err != nil {
		return nil, err
	}

	return r, nil
}

func NewApprove(fact ApproveFact) (Approve, error) {
	return Approve{
		ExtendedOperation: extras.NewExtendedOperation(ApproveHint, fact),
	}, nil
}
