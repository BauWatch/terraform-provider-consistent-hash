// Copyright BauWatch Technology B.V. 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"
	"hash/crc64"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/buraksezer/consistent"
)

var _ function.Function = ConsistentHashFunction{}

func NewConsistentHashFunction() function.Function {
	return ConsistentHashFunction{}
}

type ConsistentHashFunction struct{}

func (r ConsistentHashFunction) Metadata(_ context.Context, req function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "consistenthash"
}

func (r ConsistentHashFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:             "ConsistentHash function",
		MarkdownDescription: "Returns a ConsistentHash for a key given a set of buckets",
		Parameters: []function.Parameter{
			function.ListParameter{
				Name:                "buckets",
				MarkdownDescription: "List of buckets to distribute items over.",
				AllowNullValue:      false,
				ElementType:         basetypes.StringType{},
			},
			function.StringParameter{
				AllowNullValue:      false,
				Name:                "item",
				MarkdownDescription: "Item to get the buckets for",
			},
			function.Int32Parameter{
				Name:                "partition_count",
				MarkdownDescription: "Partition count",
			},
			function.Int32Parameter{
				Name:                "replication_count",
				MarkdownDescription: "Replication count",
			},
		},
		Return: function.StringReturn{},
	}
}

func (r ConsistentHashFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var buckets []string
	var item string
	var partitions int32
	var replicas int32

	resp.Error = function.ConcatFuncErrors(req.Arguments.Get(ctx, &buckets, &item, &partitions, &replicas))

	if resp.Error != nil {
		return
	}

	h := crcHasher{}

	c := consistent.New(stringsToMembers(buckets), consistent.Config{
		PartitionCount:    int(partitions),
		Hasher:            h,
		ReplicationFactor: int(replicas),
	})

	b := c.LocateKey([]byte(item))

	resp.Error = function.ConcatFuncErrors(resp.Result.Set(ctx, b.String()))
}

type stringMember string

var _ consistent.Member = stringMember("")

func (s stringMember) String() string {
	return string(s)
}

func stringsToMembers(ss []string) []consistent.Member {
	ms := make([]consistent.Member, 0, len(ss))

	for _, s := range ss {
		ms = append(ms, stringMember(s))
	}

	return ms
}

type crcHasher struct{}

func (c crcHasher) Sum64(data []byte) uint64 {
	h := crc64.New(crc64.MakeTable(crc64.ECMA))
	h.Write(data)
	return h.Sum64()
}
