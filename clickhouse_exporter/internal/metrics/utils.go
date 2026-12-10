package metrics

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/rs/zerolog/log"
)

type MetricsUri struct {
	Query                                             float64 `json:"Query"`
	Merge                                             float64 `json:"Merge"`
	MergeParts                                        float64 `json:"MergeParts"`
	Move                                              float64 `json:"Move"`
	PartMutation                                      float64 `json:"PartMutation"`
	ReplicatedFetch                                   float64 `json:"ReplicatedFetch"`
	ReplicatedSend                                    float64 `json:"ReplicatedSend"`
	ReplicatedChecks                                  float64 `json:"ReplicatedChecks"`
	BackgroundMergesAndMutationsPoolTask              float64 `json:"BackgroundMergesAndMutationsPoolTask"`
	BackgroundMergesAndMutationsPoolSize              float64 `json:"BackgroundMergesAndMutationsPoolSize"`
	BackgroundFetchesPoolTask                         float64 `json:"BackgroundFetchesPoolTask"`
	BackgroundFetchesPoolSize                         float64 `json:"BackgroundFetchesPoolSize"`
	BackgroundCommonPoolTask                          float64 `json:"BackgroundCommonPoolTask"`
	BackgroundCommonPoolSize                          float64 `json:"BackgroundCommonPoolSize"`
	BackgroundMovePoolTask                            float64 `json:"BackgroundMovePoolTask"`
	BackgroundMovePoolSize                            float64 `json:"BackgroundMovePoolSize"`
	BackgroundSchedulePoolTask                        float64 `json:"BackgroundSchedulePoolTask"`
	BackgroundSchedulePoolSize                        float64 `json:"BackgroundSchedulePoolSize"`
	BackgroundBufferFlushSchedulePoolTask             float64 `json:"BackgroundBufferFlushSchedulePoolTask"`
	BackgroundBufferFlushSchedulePoolSize             float64 `json:"BackgroundBufferFlushSchedulePoolSize"`
	BackgroundDistributedSchedulePoolTask             float64 `json:"BackgroundDistributedSchedulePoolTask"`
	BackgroundDistributedSchedulePoolSize             float64 `json:"BackgroundDistributedSchedulePoolSize"`
	BackgroundMessageBrokerSchedulePoolTask           float64 `json:"BackgroundMessageBrokerSchedulePoolTask"`
	BackgroundMessageBrokerSchedulePoolSize           float64 `json:"BackgroundMessageBrokerSchedulePoolSize"`
	CacheDictionaryUpdateQueueBatches                 float64 `json:"CacheDictionaryUpdateQueueBatches"`
	CacheDictionaryUpdateQueueKeys                    float64 `json:"CacheDictionaryUpdateQueueKeys"`
	DiskSpaceReservedForMerge                         float64 `json:"DiskSpaceReservedForMerge"`
	DistributedSend                                   float64 `json:"DistributedSend"`
	QueryPreempted                                    float64 `json:"QueryPreempted"`
	TCPConnection                                     float64 `json:"TCPConnection"`
	MySQLConnection                                   float64 `json:"MySQLConnection"`
	HTTPConnection                                    float64 `json:"HTTPConnection"`
	InterserverConnection                             float64 `json:"InterserverConnection"`
	PostgreSQLConnection                              float64 `json:"PostgreSQLConnection"`
	OpenFileForRead                                   float64 `json:"OpenFileForRead"`
	OpenFileForWrite                                  float64 `json:"OpenFileForWrite"`
	Compressing                                       float64 `json:"Compressing"`
	Decompressing                                     float64 `json:"Decompressing"`
	ParallelCompressedWriteBufferThreads              float64 `json:"ParallelCompressedWriteBufferThreads"`
	ParallelCompressedWriteBufferWait                 float64 `json:"ParallelCompressedWriteBufferWait"`
	TotalTemporaryFiles                               float64 `json:"TotalTemporaryFiles"`
	TemporaryFilesForSort                             float64 `json:"TemporaryFilesForSort"`
	TemporaryFilesForAggregation                      float64 `json:"TemporaryFilesForAggregation"`
	TemporaryFilesForJoin                             float64 `json:"TemporaryFilesForJoin"`
	TemporaryFilesForMerge                            float64 `json:"TemporaryFilesForMerge"`
	TemporaryFilesUnknown                             float64 `json:"TemporaryFilesUnknown"`
	Read                                              float64 `json:"Read"`
	RemoteRead                                        float64 `json:"RemoteRead"`
	Write                                             float64 `json:"Write"`
	NetworkReceive                                    float64 `json:"NetworkReceive"`
	NetworkSend                                       float64 `json:"NetworkSend"`
	SendScalars                                       float64 `json:"SendScalars"`
	SendExternalTables                                float64 `json:"SendExternalTables"`
	QueryThread                                       float64 `json:"QueryThread"`
	ReadonlyReplica                                   float64 `json:"ReadonlyReplica"`
	MemoryTracking                                    float64 `json:"MemoryTracking"`
	MemoryTrackingUncorrected                         float64 `json:"MemoryTrackingUncorrected"`
	MergesMutationsMemoryTracking                     float64 `json:"MergesMutationsMemoryTracking"`
	EphemeralNode                                     float64 `json:"EphemeralNode"`
	ZooKeeperSession                                  float64 `json:"ZooKeeperSession"`
	ZooKeeperWatch                                    float64 `json:"ZooKeeperWatch"`
	ZooKeeperRequest                                  float64 `json:"ZooKeeperRequest"`
	DelayedInserts                                    float64 `json:"DelayedInserts"`
	ContextLockWait                                   float64 `json:"ContextLockWait"`
	StorageBufferRows                                 float64 `json:"StorageBufferRows"`
	StorageBufferBytes                                float64 `json:"StorageBufferBytes"`
	DictCacheRequests                                 float64 `json:"DictCacheRequests"`
	Revision                                          float64 `json:"Revision"`
	VersionInteger                                    float64 `json:"VersionInteger"`
	RWLockWaitingReaders                              float64 `json:"RWLockWaitingReaders"`
	RWLockWaitingWriters                              float64 `json:"RWLockWaitingWriters"`
	RWLockActiveReaders                               float64 `json:"RWLockActiveReaders"`
	RWLockActiveWriters                               float64 `json:"RWLockActiveWriters"`
	GlobalThread                                      float64 `json:"GlobalThread"`
	GlobalThreadActive                                float64 `json:"GlobalThreadActive"`
	GlobalThreadScheduled                             float64 `json:"GlobalThreadScheduled"`
	LocalThread                                       float64 `json:"LocalThread"`
	LocalThreadActive                                 float64 `json:"LocalThreadActive"`
	LocalThreadScheduled                              float64 `json:"LocalThreadScheduled"`
	MergeTreeDataSelectExecutorThreads                float64 `json:"MergeTreeDataSelectExecutorThreads"`
	MergeTreeDataSelectExecutorThreadsActive          float64 `json:"MergeTreeDataSelectExecutorThreadsActive"`
	MergeTreeDataSelectExecutorThreadsScheduled       float64 `json:"MergeTreeDataSelectExecutorThreadsScheduled"`
	BackupsThreads                                    float64 `json:"BackupsThreads"`
	BackupsThreadsActive                              float64 `json:"BackupsThreadsActive"`
	BackupsThreadsScheduled                           float64 `json:"BackupsThreadsScheduled"`
	RestoreThreads                                    float64 `json:"RestoreThreads"`
	RestoreThreadsActive                              float64 `json:"RestoreThreadsActive"`
	RestoreThreadsScheduled                           float64 `json:"RestoreThreadsScheduled"`
	MarksLoaderThreads                                float64 `json:"MarksLoaderThreads"`
	MarksLoaderThreadsActive                          float64 `json:"MarksLoaderThreadsActive"`
	MarksLoaderThreadsScheduled                       float64 `json:"MarksLoaderThreadsScheduled"`
	IOPrefetchThreads                                 float64 `json:"IOPrefetchThreads"`
	IOPrefetchThreadsActive                           float64 `json:"IOPrefetchThreadsActive"`
	IOPrefetchThreadsScheduled                        float64 `json:"IOPrefetchThreadsScheduled"`
	IOWriterThreads                                   float64 `json:"IOWriterThreads"`
	IOWriterThreadsActive                             float64 `json:"IOWriterThreadsActive"`
	IOWriterThreadsScheduled                          float64 `json:"IOWriterThreadsScheduled"`
	IOThreads                                         float64 `json:"IOThreads"`
	IOThreadsActive                                   float64 `json:"IOThreadsActive"`
	IOThreadsScheduled                                float64 `json:"IOThreadsScheduled"`
	CompressionThread                                 float64 `json:"CompressionThread"`
	CompressionThreadActive                           float64 `json:"CompressionThreadActive"`
	CompressionThreadScheduled                        float64 `json:"CompressionThreadScheduled"`
}
