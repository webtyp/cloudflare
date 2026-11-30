| Test | Rule |
|---|---|
| [TestAdapterExec_MissingCountIsAnError](../d1/session_test.go) | AdapterExec_MissingCountIsAnError |
| [TestAdapterExec_OtherErrorIsReturnedAsItCame](../d1/session_test.go) | AdapterExec_OtherErrorIsReturnedAsItCame |
| [TestAdapterExec_ReportsRowsChanged](../d1/session_test.go) | AdapterExec_ReportsRowsChanged |
| [TestAdapterExec_UniqueViolationIsDuplicate](../d1/session_test.go) | AdapterExec_UniqueViolationIsDuplicate |
| [TestAssuranceAnonymous](../tests/assurance_test.go) | AssuranceAnonymous |
| [TestEdgeConformance](../tests/edge_conformance_test.go) | EdgeConformance |
| [TestEdgeContext_RawQuery](../tests/edge_params_test.go) | a request for `https://example.com/api/q?a=1&b=two`: `Path()` is `/api/q`, `RawQuery()` is `a=1&b=two`; for `https://example.com/api/q`, `RawQuery()` is `""` |
| [TestEdgeLiteralBeatsParameterAcrossMethods](../tests/edge_params_test.go) | EdgeLiteralBeatsParameterAcrossMethods |
| [TestEdgeParamsAreNotContextValues](../tests/edge_params_test.go) | EdgeParamsAreNotContextValues |
| [TestEdgeParamsResetPerRequest](../tests/edge_params_test.go) | EdgeParamsResetPerRequest |
| [TestEdgeRegistrationRejectsWildcard](../tests/edge_params_test.go) | EdgeRegistrationRejectsWildcard |
| [TestEdgeSubtreeRouteStillMatches](../tests/edge_params_test.go) | EdgeSubtreeRouteStillMatches |
| [TestFiles_BucketFailureIs502AndKeepsTheCause](../tests/files_test.go) | Files_BucketFailureIs502AndKeepsTheCause |
| [TestFiles_GeneratedKeysAreNotGuessable](../tests/files_test.go) | a generated key carries 128 bits from the CSPRNG and never repeats |
| [TestFiles_MountRegistersUploadPrivateAndServePublic](../tests/files_test.go) | Files_MountRegistersUploadPrivateAndServePublic |
| [TestFiles_NewRejectsPrefixWithoutSlash](../tests/files_test.go) | Files_NewRejectsPrefixWithoutSlash |
| [TestFiles_PrivateServeRequiresRead](../tests/files_test.go) | a Private store serves only to a caller holding files/Read |
| [TestFiles_PerOwnerIsolatesUsers](../tests/files_test.go) | Files_PerOwnerIsolatesUsers |
| [TestFiles_PerOwnerReplacesPriorUpload](../tests/files_test.go) | Files_PerOwnerReplacesPriorUpload |
| [TestFiles_PerOwnerValidationFailureDoesNotOverwriteData](../tests/files_test.go) | Files_PerOwnerValidationFailureDoesNotOverwriteData |
| [TestFiles_ServeReturnsBytesAndNoSniff](../tests/files_test.go) | Files_ServeReturnsBytesAndNoSniff |
| [TestFiles_ServeUnknownKeyIs404](../tests/files_test.go) | Files_ServeUnknownKeyIs404 |
| [TestFiles_UploadRejectsLyingContentType](../tests/files_test.go) | Files_UploadRejectsLyingContentType |
| [TestFiles_UploadRejectsSVG](../tests/files_test.go) | Files_UploadRejectsSVG |
| [TestFiles_UploadStoresRealTypeAndServerKey](../tests/files_test.go) | Files_UploadStoresRealTypeAndServerKey |
| [TestFiles_UploadTooLargeIsRejectedBeforeReadingBody](../tests/files_test.go) | Files_UploadTooLargeIsRejectedBeforeReadingBody |
| [TestMiddleware_WrappedOnceNotPerRequest](../tests/edge_middleware_compile_test.go) | Middleware_WrappedOnceNotPerRequest |
| [TestNewEdgeDoesNotUseSessions](../d1/session_test.go) | NewEdgeDoesNotUseSessions |
| [TestNullBookmarkIsIgnored](../d1/session_test.go) | NullBookmarkIsIgnored |
| [TestR2Files_Conformance](../tests/r2_files_test.go) | R2Files_Conformance |
| [TestR2Files_RemoveMissingIsNotExist](../tests/r2_files_test.go) | R2Files_RemoveMissingIsNotExist |
| [TestR2_BinaryRoundtrip](../tests/r2_test.go) | R2_BinaryRoundtrip |
| [TestR2_NotFound](../tests/r2_test.go) | R2_NotFound |
| [TestReady_SignalsItsOwnInstanceNotASharedGlobal](../tests/ready_handshake_test.go) | Ready_SignalsItsOwnInstanceNotASharedGlobal |
| [TestRequest_HeaderIsCaseInsensitive](../workers/request_internal_test.go) | Request_HeaderIsCaseInsensitive |
| [TestResponse_WriteAccumulatesBody](../workers/response_internal_test.go) | Response_WriteAccumulatesBody |
| [TestResponse_WriteStringEmpty](../workers/response_internal_test.go) | Response_WriteStringEmpty |
| [TestSessionChainsBookmarks](../d1/session_test.go) | SessionChainsBookmarks |
| [TestWorkerRuntime_HasNoWebAssembly](../tests/worker_runtime_test.go) | WorkerRuntime_HasNoWebAssembly |
| [TestWorkerRuntime_StartsOncePerIsolate](../tests/worker_runtime_test.go) | WorkerRuntime_StartsOncePerIsolate |
