# Changelog

## [v0.82.0](https://github.com/yagihash/rivus-bench/compare/v0.81.0...v0.82.0) - 2027-01-02

### Features
- feat(axes): twice, one place written two times in a row (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1292
- feat(axes): twice, one place written two times in a row (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1294
- feat(axes): origin, a converted struct shares what it points at (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1296
### Bug Fixes
- fix(readme): the number of callback variants, checked by the counts test by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1288
- fix(axes): origin's recv-any-fn waits for the send, so that its runs agree by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1291
- fix(axes): origin's conv-anon declares no type that it does not use (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1298
- fix(library): a table with an unknown slot is an error by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1300
- fix(library): a glob that matches no fixture is an error of the take by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1301
### Other changes
- test(axes): the bystander pair test fails when a plan gives no names by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1290
- feat(library): the package that generates the Go library fixtures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1293
- feat(library): take the truth of the open Go library fixtures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1295
- feat(library): the mains that an analyzer is given decide the verdict by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1297
- feat(library): truth-diff and the coverage table read library/ by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1299

## [v0.81.0](https://github.com/yagihash/rivus-bench/compare/v0.80.0...v0.81.0) - 2027-01-02

### Features
- feat(axes): origin, a pointer variable bound by a closure or **T (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1274
- feat(axes): origin, a pointer taken out of an argument into a new struct (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1275
- feat(axes): origin, an object that comes back as an interface value (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1276
- feat(axes): origin, a write into nested maps of any (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1277
- feat(axes): overwrite, a function that writes the old value back (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1278
- feat(axes): origin, append into the array of an older slice (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1279
- feat(axes): origin, an object taken out of a set by a loop (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1280
- feat(axes): origin, an object taken out of a map key (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1281
- feat(axes): origin, a stream controller taken out of a container (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1282
- feat(axes): origin, an object stored by an indirect setter call (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1284
- feat(axes): origin, a method returning an object holding its receiver by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1285
- feat(axes): callback, a method that fmt calls (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1286
- feat(axes): bystander, an unrelated Iterable beside a writing loop (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1287
### Bug Fixes
- fix(truth): a Dart take names the analyzer's failure first by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1283
### Other changes
- ci: move the Dart xmod combos checks from dart-4 to dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1272

## [v0.80.0](https://github.com/yagihash/rivus-bench/compare/v0.79.0...v0.80.0) - 2027-01-01

### Features
- feat(axes): origin, a new channel that is kept and returned (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1258
- feat(axes): origin, an object a range loop takes out of a map key (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1259
- feat(axes): origin, a channel reached through the keys of a map (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1260
- feat(programs): an empty main in every Dart program by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1261
- feat(axes): origin, one object that a function returns under two names (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1262
- feat(axes): depth, field paths deeper than five levels (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1264
- feat(axes): origin, a struct copied and written back over itself (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1265
- feat(axes): origin, a write into an object some steps inside another (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1266
- feat(axes): origin, an object put into a container less directly (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1267
- feat(axes): origin, json fills the object that a field already holds (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1268
- feat(axes): origin, a new object that is kept and returned (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1269
- feat(axes): origin, a new object that is kept and returned (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1270
- feat(axes): origin, an object that goes through a Future (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1271
### Bug Fixes
- fix(programs): memfs, a dead branch no data decides is not data_dependent by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1254
### Dependencies
- chore(deps): update yagihash/actions action to v0.4.2 by @renovate[bot] in https://github.com/yagihash/rivus-bench/pull/1257
### Other changes
- fix(programs): four controls that the code decides are not data_dependent by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1256
- docs(spec): how a tool reads the committed Dart and Rust programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1263

## [v0.79.0](https://github.com/yagihash/rivus-bench/compare/v0.78.0...v0.79.0) - 2026-12-31

### Features
- feat(axes): origin, an object that a function makes inside its result (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1246
- feat(axes): origin, a struct value copied out of or into a list (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1248
- feat(axes): origin, a value receiver behind a two-branch interface (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1249
- feat(axes): origin, a reference into an array stored in another argument (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1250
- feat(axes): origin, the values of a map returned by a function or a getter (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1251
- feat(axes): origin, a value of a map taken by reduce or an iterator (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1252
- feat(axes): origin, an object held in a dynamic field (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1253

## [v0.78.0](https://github.com/yagihash/rivus-bench/compare/v0.77.0...v0.78.0) - 2026-12-31

### Features
- feat(axes): origin, an element appended by a method or reached by a returned address (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1239
- feat(axes): field, a dynamic method that returns a new object (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1244
- feat(axes): callback, the reviver of the JSON decoder (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1245
### Other changes
- feat(axes): origin, a caller's struct put into a list by a function (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1241
- feat(axes): origin, two results that share one object (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1242
- feat(axes): index, an object put into a map through a wider type (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1243

## [v0.77.0](https://github.com/yagihash/rivus-bench/compare/v0.76.0...v0.77.0) - 2026-12-31

### Features
- feat(axes): closure that reads one field of a captured object (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1229
- feat(axes): origin, an object put into or out of a container (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1230
- feat(axes): field, getters behind an abstract or dynamic receiver (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1231
- feat(axes): origin, a write through the values of a map (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1232
- feat(axes): origin, an interface element appended, searched, or of two types (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1236
- feat(axes): index, an element read through a wider static type (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1237
- feat(axes): interp, an object written into a string and split again (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1238
### Bug Fixes
- fix(axes): the closures that read a captured object are arrows (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1233
- fix(harness): a flow check that runs past its time limit says so by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1235
### Dependencies
- chore(deps): update Rust to 1.101.0 and take its truth again by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1234
### Other changes
- docs: SPEC §11 says what is special in the new mapkey and type variants by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1226
- chore: Renovate lists new toolchains on the dashboard and opens no pull request by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1227

## [v0.76.0](https://github.com/yagihash/rivus-bench/compare/v0.75.0...v0.76.0) - 2026-12-31

### Features
- feat(axes): origin, a copy or an address handed on inside another object (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1215
- feat(axes): origin, a write through a returned list element (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1217
- feat(axes): origin, a write through a returned list element (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1220
- feat(axes): origin, one object in two fields of a wrapped result (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1221
- feat(axes): origin, one object in two fields of a wrapped result (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1222
- feat(axes): origin, writes through a list of registered objects (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1223
- feat(axes): index, the keys of a map taken out by a function (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1224
- feat(axes): origin, a type parameter narrowed twice (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1225
### Other changes
- ci: run the Dart scale checks in the shorter job by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1219

## [v0.75.0](https://github.com/yagihash/rivus-bench/compare/v0.74.0...v0.75.0) - 2026-12-30

### Features
- feat(axes): writer, compressed text read with gzip.NewReader (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1199
- feat(stdlib): a field of an object taken out of a Go container by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1200
- feat(axes): depfield axis, a value in a deep field of a dependency (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1203
- feat(axes): depfield, lists, long chains and two paths in a dependency (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1204
- feat(axes): origin, a pointer through named types and deep structs (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1212
- feat(axes): writer from a field, a copy or a variadic parameter (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1213
### Bug Fixes
- fix(axes): refuse an empty second control in a table by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1194
### Other changes
- feat(axes): origin for Dart, an object held by a made holder by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1196
- feat(axes): origin for Rust, an object held by the one a function makes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1197
- feat(axes): request, a proxy that rewrites the host (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1198
- feat(stdlib): a field of an object taken out of a Dart collection by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1201
- feat(stdlib): a field of an object taken out of a Rust collection by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1202
- feat(axes): depfield, a registered function gets the deep field (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1205
- fix(stdlib): the object rows show which element is taken (Rust, Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1206
- chore(axes): tidy the module rbstoredep before its first release (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1207
- docs: a listed implicit call that is not observed fails the stdlib take by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1208
- feat(axes): origin, a chosen struct that holds the pointer (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1209
- feat(axes): origin, the pointer comes back in a result (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1210
- feat(axes): origin, chained calls of a method that returns its receiver (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1211
- docs: SPEC names the writer variants that write in another way by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1214

## [v0.74.0](https://github.com/yagihash/rivus-bench/compare/v0.73.0...v0.74.0) - 2026-12-30

### Features
- feat(axes): a pair can have a second control by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1185
- feat(axes): origin, an object held behind an interface (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1188
- feat(axes): origin, two names for one holder (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1189
- feat(axes): fnval, a known function mixed with a package variable (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1190
- feat(axes): origin, a constructor that holds a map, a buffer or a copy (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1192
- feat(axes): origin, json.Unmarshal through a second pointer (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1193
### Other changes
- fix(axes): correct texts on late, dep, writer, request and field by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1180
- test(axes): the dep twins keep the code of the dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1182
- refactor(combos): compile the Rust runtime once in combo fixtures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1183
- test(truth): TestStdGoroutineCall gives the same result on every run by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1184
- feat(axes): origin axis, constructors that hold the read object (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1186
- feat(axes): origin, a struct copy that shares a pointer (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1187
- docs: SPEC names the fnval variants and the exception of name-iface by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1191

## [v0.73.0](https://github.com/yagihash/rivus-bench/compare/v0.72.0...v0.73.0) - 2026-12-28

### Features
- feat(axes): index, a field of a parameter's element in five more ways by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1157
- feat(axes): callback axis, a std callback that reads its element by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1158
- feat(axes): late axis for Dart and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1160
- feat(axes): defer--recover, the value of a panic read by the deferred function (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1161
- feat(axes): index, a value put into a map and taken out by its key by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1162
- feat(stdlib): sync.Map, http.Header, HashSet, VecDeque and BinaryHeap rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1164
- feat(axes): callback--syncmap, and a name for a std value's method (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1165
- feat(axes): alias, a write through a returned pointer (Go, Dart, Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1169
- feat(harness): Go calls that a dependency makes, and a second vendored module by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1172
- feat(axes): dep axis, a function that a dependency calls (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1173
- feat(axes): writer, a writer that wraps another one (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1174
- feat(axes): field, a generic box behind an interface and embedded by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1176
- feat(stdlib): errors of http.Client and strings.Replacer (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1177
- feat(axes): chan axis, a reply that comes back over a channel (Go, Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1178
### Bug Fixes
- fix(axes): index--param-max-fld takes the second element by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1163
- fix(harness): the Go take fails on a call that std makes on its own goroutine by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1170
- fix(harness): the Dart take fails on a callback std runs from the loop by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1171
### Other changes
- docs(axes): correct four sentences on the defer axis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1155
- feat(axes): late axis, function registered before assignment (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1159
- fix(axes): index--param-max-fld has the largest key in the middle by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1166
- feat(axes): bystander axis, an unrelated type that implements a std interface by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1167
- fix(axes): bystander--text reads the text back as a program would by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1168
- feat(axes): request axis, a request changed before it is sent (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1175
- feat(axes): closure, two closures over one variable (Go, Dart, Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1179

## [v0.72.0](https://github.com/yagihash/rivus-bench/compare/v0.71.0...v0.72.0) - 2026-12-28

### Other changes
- feat(axes): defer axis, a deferred function that reads a later value (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1152
- feat(axes): defer--direct, a deferred sink call (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1154

## [v0.71.0](https://github.com/yagihash/rivus-bench/compare/v0.70.0...v0.71.0) - 2026-12-26

### Bug Fixes
- fix(programs): check other-request against the run and correct the rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1143
- fix(programs): every layer marker is used by a row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1145
- fix(programs): correct the suspected hop edges by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1146
- fix(programs): data_dependent of dead branches, paths of captures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1149
### Other changes
- fix(programs): derive ctxs from the hops by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1141
- test(programs): compare reason, data_dependent and edges with the Go rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1144
- refactor(programs): drop also_axes, also_reason and data_reason by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1147
- refactor(programs): drop uses.kinds by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1148
- test(programs): cover the called and flow cases of the program checks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1150
- docs(programs): when data_dependent marks a row, and two stale names by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1151

## [v0.70.0](https://github.com/yagihash/rivus-bench/compare/v0.69.0...v0.70.0) - 2026-12-25

### Features
- feat: tostring scale shape for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1121
- feat: tostring scale shape for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1123
- feat: cursors scale shape for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1126
- feat: cursors scale shape for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1128
- feat: observed scale shape for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1130
- feat: observed scale shape for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1131
- feat: observed scale shape for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1132
### Bug Fixes
- fix(scale): cursors commits no program twice by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1127
- fix(programs): check the kind names of Rust programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1138
- fix(programs): ctxs of eventbus as their paths are by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1140
### Dependencies
- chore(deps): update songmu/tagpr action to v1.22.1 by @renovate[bot] in https://github.com/yagihash/rivus-bench/pull/1136
### Other changes
- ci: give the Dart scale checks a step of their own in dart-2 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1119
- feat: tostring scale shape for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1122
- docs: SPEC §9 for the tostring scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1124
- feat: cursors scale shape for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1125
- docs: SPEC §9 for the cursors scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1129
- fix(scale): observed refuses a product of -n and -chain above 100000 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1133
- docs: SPEC §9 for the observed scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1134
- docs: SPEC on ref and return in program rows, and on visitor by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1135
- fix(scale): check-scale compares the dependency of wrapdep by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1137
- docs: SPEC on what a context in a program row means by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1139

## [v0.69.0](https://github.com/yagihash/rivus-bench/compare/v0.68.0...v0.69.0) - 2026-12-25

### Features
- feat: add the exchange holdout program in Rust (part 1 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1108
- feat: add the visitor scale shape for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1115
- feat: add the visitor scale shape for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1116
### Bug Fixes
- fix(programs): exchange's lookup marks follow one rule by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1112
- fix(programs): exchange (Rust) lists only what its source uses by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1117
### Dependencies
- chore(deps): update dart-lang/setup-dart action to v1.9.0 by @renovate[bot] in https://github.com/yagihash/rivus-bench/pull/1079
### Other changes
- feat: add the exchange holdout program in Rust (part 2 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1110
- feat: add the visitor scale shape for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1111
- ci: move the small Rust checks from rust-5 to rust-4 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1113
- chore: docsearch and memfs are no longer holdouts in Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1114
- docs: describe the visitor scale shape in SPEC section 9 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1118

## [v0.68.0](https://github.com/yagihash/rivus-bench/compare/v0.67.0...v0.68.0) - 2026-12-25

### Features
- feat(axes): writer axis, a value written through an io.Writer (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1063
- feat: add the exchange holdout program in Go (part 2 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1069
- feat: add the unwind scale shape (Go and Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1081
- feat: add the exchange holdout program in Dart (part 1 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1084
- feat: add the tables scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1090
- feat: add the funnel scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1094
- feat: add the sheet holdout program in Rust (part 1 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1097
- feat: add the sheet holdout program in Rust (part 2 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1099
### Bug Fixes
- fix(programs): name every context on a row's path in ctxs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1076
- fix(truthdiff): find the pull request of a program's coverage row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1082
- fix(programs): name file and pkg in ctxs, and check it by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1088
- fix(programs): name file in ctxs of the holdout programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1091
- fix(programs): check exchange once more before its release (Go, Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1093
- fix(programs): complete the paths of exchange (Go, Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1095
- fix(truthdiff): find the PR of a program's coverage row on a state change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1098
- fix(programs): correct one control of sheet (Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1103
- fix(programs): complete the lookup marks of the other-field controls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1104
### Other changes
- fix(harness): Go take: a deferred Close of an os file is a std call by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1065
- feat: add the exchange holdout program in Go (part 1 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1067
- ci: put the short jobs together, 35 jobs in place of 55 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1068
- fix(harness): Dart take: via_entry is a member of the SDK only by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1070
- ci: the release pull request requires main's CI, not a second full run by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1071
- refactor(scale): common parts for shapes in a module cache or in two languages by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1072
- ci: run the checks in 16 jobs in place of 37 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1073
- ci(ghmint): give the gate's policy a read of Actions by @yagihash in https://github.com/yagihash/rivus-bench/pull/1074
- ci(ghmint): add the reviewer agent's read-only policy by @yagihash in https://github.com/yagihash/rivus-bench/pull/1075
- feat: add the adapters scale shape and a knob that puts it into a dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1077
- ci: more room in the Dart jobs, one step per Rust combos direction by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1078
- feat(harness): a program's ctxs must agree with its via by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1080
- ci: split rust-2, retry release API calls, read before grep by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1085
- feat: add the exchange holdout program in Dart (part 2 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1087
- refactor(scale): leftovers of the shapes in a dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1089
- ci: auto-merge decides on the pull request as it is when the job runs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1092
- ci: move steps between the Rust jobs and between the Dart jobs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1096
- fix(harness): stop a program's take at its first failure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1102
- fix(harness): the check of ctxs knows every edge and await-std entry by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1101
- docs: correct statements on ctxs, unwind and the build files in SPEC by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1100
- fix(programs): correct ctxs of repo and router and one mark of sheet by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1105
- chore(deps): update Dart to 3.14.5 and take its truth again by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1106
- feat(harness): compare a program's reach.json with itself and across languages by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1107

## [v0.67.0](https://github.com/yagihash/rivus-bench/compare/v0.66.0...v0.67.0) - 2026-12-24

### Features
- feat: add the sheet holdout program in Go (part 1 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1047
- feat(axes): options axis, functional options in a vendored dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1058
### Bug Fixes
- fix(axes): keep the options dependency out of the root module by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1060
- fix: correct the sheet holdout program before release (Go, Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1061
### Dependencies
- chore(deps): update actions/upload-pages-artifact action to v5.0.1 by @renovate[bot] in https://github.com/yagihash/rivus-bench/pull/1056
### Other changes
- ci: choose the programs parts by size, not by the holdout mark by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1045
- feat(harness): Go probes: range over a value whose type is of another package by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1048
- feat(harness): Go take: two calls of one name on a line by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1049
- feat: add the sheet holdout program in Go (part 2 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1051
- feat(harness): Dart take: named constructors and getters of SDK classes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1050
- docs: correct SPEC sections 9 and 11 and four comments by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1052
- refactor(scale): decide each shape's dependency in one place by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1054
- feat(harness): Dart take: static receiver types from the analyzer by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1055
- feat: add the sheet holdout program in Dart (part 1 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1053
- perf(harness): run the scenarios of a program's take in parallel by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1057
- feat: add the sheet holdout program in Dart (part 2 of 2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1059
- feat(harness): an axis table may name its types by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1062
- chore: docsearch and memfs are no longer holdouts in Go and Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1064

## [v0.66.0](https://github.com/yagihash/rivus-bench/compare/v0.65.0...v0.66.0) - 2026-12-24

### Features
- feat: add the wrapdep scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1041
- feat(axes): add the Dart stream axis by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1040
### Other changes
- feat(axes): add alias variants held-* and set-narrowed by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1038
- feat(axes): add hostdep variants wrap and wrap-twice (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1042
- fix(axes): drop needless lines from the new Rust alias variants by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1043
- test: the last skips on a missing tool fail in CI by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1044

## [v0.65.0](https://github.com/yagihash/rivus-bench/compare/v0.64.0...v0.65.0) - 2026-12-23

### Features
- feat: add the recclosure scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1035
### Bug Fixes
- fix(scale): correct recclosure and twice before their first release by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1037
### Other changes
- test: run the Dart program tests in CI, fail in CI on a helper failure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1031
- docs: give SPEC §11 counts as one table of current totals by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1032
- test: build the axes test tables from the plan by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1034
- feat: add the twice scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1036

## [v0.64.0](https://github.com/yagihash/rivus-bench/compare/v0.63.0...v0.64.0) - 2026-12-23

### Features
- feat(axes): closure--write-*, a closure that writes an outer object's field by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1028
- feat(axes): field--box-*, an object in a type parameter's field by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1030

## [v0.63.0](https://github.com/yagihash/rivus-bench/compare/v0.62.0...v0.63.0) - 2026-12-23

### Features
- feat(axes): add the shared axis (Go, Dart, Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1027
### Other changes
- test: fail in CI, not skip, when a toolchain is missing by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1025

## [v0.62.0](https://github.com/yagihash/rivus-bench/compare/v0.61.0...v0.62.0) - 2026-12-23

### Features
- feat(axes): Dart throwstd and throwdep axes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1024
### Other changes
- test: fail on a missing cargo in CI and tidy review points by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1022

## [v0.61.0](https://github.com/yagihash/rivus-bench/compare/v0.60.0...v0.61.0) - 2026-12-23

### Features
- feat(axes): Dart hostdep axis, a callback into a hosted dependency by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1021
### Dependencies
- fix(deps): update dependency analyzer to ^14.8.0 by @renovate[bot] in https://github.com/yagihash/rivus-bench/pull/1017
### Other changes
- ci: check that the committed Dart fixtures compile as they are by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1018
- test: move shared helpers, and fail on a Rust skip in CI by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1020

## [v0.60.0](https://github.com/yagihash/rivus-bench/compare/v0.59.0...v0.60.0) - 2026-12-22

### Features
- feat(axes): alias through a real Dart setter and getter by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1015
### Bug Fixes
- fix: make committed Dart fixtures compile when a local hid the probe by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1016
### Other changes
- test(scale): fail on a broken rustc link in CI; share cross-language helpers by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1012
- fix(axes): write the variant list of _meta.json on a take with -only by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1014

## [v0.59.0](https://github.com/yagihash/rivus-bench/compare/v0.58.1...v0.59.0) - 2026-12-22

### Features
- feat(axes): alias made by a setter (alias--set-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1008
- feat(axes): alias returned by a function or a getter (alias--ret-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1010
- feat(axes): one new object leaving the callee two ways (alias--new-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1011

## [v0.58.1](https://github.com/yagihash/rivus-bench/compare/v0.58.0...v0.58.1) - 2026-12-22

### Bug Fixes
- fix(truthdiff): tie added and removed scale programs to their pull request by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1005
### Other changes
- ci: run the Dart tests of harness/scale, check the smoke shape list by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1002
- test(scale): close three gaps in the scale tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1004
- refactor(scale): one place for dry slot, ctx field name, knob shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1006
- docs: SPEC §9 and §5, the Rust stack for hooks -nest and perf sizes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1007

## [v0.58.0](https://github.com/yagihash/rivus-bench/compare/v0.57.0...v0.58.0) - 2026-12-22

### Features
- feat: hooks for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/998
- feat: hooks for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/999
- feat: hooks for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1000
### Other changes
- test(scale): check the overlap with -rebuild/-filled, narrow a skip by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/994
- refactor(scale): one function for the overlap handler's slot by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/996
- feat: hooks shape table and knobs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/997
- docs: SPEC §9 for hooks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/1001

## [v0.57.0](https://github.com/yagihash/rivus-bench/compare/v0.56.0...v0.57.0) - 2026-12-22

### Features
- feat: treewalk for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/980
- feat: treewalk for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/981
- feat: treewalk for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/983
- feat: ctxscc for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/990
### Bug Fixes
- fix(truthdiff): tie perf-meta rows to their pull request by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/984
- fix(scale): knob default, language cap, sink id and knob message by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/988
### Other changes
- chore(.claude): drop the PR size rule by @yagihash in https://github.com/yagihash/rivus-bench/pull/967
- feat: treewalk shape table, cap 1000, committed sizes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/978
- chore(renovate): reword the pub update-lockfile rule's description by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/982
- docs: SPEC §9 for treewalk by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/985
- ci: build every scale shape in the N = 1000 smoke by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/986
- docs: SPEC §9 wording fixes for wide, wrap and recvswap by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/987
- feat: ctxscc shape table and -closures knob by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/989
- feat: ctxscc for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/991
- feat: ctxscc for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/992
- docs: SPEC §9 for ctxscc by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/993

## [v0.56.0](https://github.com/yagihash/rivus-bench/compare/v0.55.1...v0.56.0) - 2026-12-22

### Features
- feat: recvswap shape table, -depth option and meta fields by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/968
- feat: recvswap shape of the scale generator for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/975
- feat: recvswap for Rust, with its committed n3 and n12 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/976
### Other changes
- ci: remove the warn-only pr-size job and its script by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/970
- perf(scale): count the passes once in CheckPasses by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/973
- chore(renovate): keep pub ranges instead of pinning them by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/972
- feat: recvswap shape of the scale generator for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/974
- docs: SPEC §9 for the recvswap scale shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/977

## [v0.55.1](https://github.com/yagihash/rivus-bench/compare/v0.55.0...v0.55.1) - 2026-12-22

### Other changes
- perf: make gen-scale linear in N for shapes with dry sinks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/964
- docs: SPEC §5/§9 and doc comments for bigdep, wide and wrap by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/966

## [v0.55.0](https://github.com/yagihash/rivus-bench/compare/v0.54.0...v0.55.0) - 2026-12-21

### Features
- feat: bigdep for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/949
- feat: wide shape and size knob table for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/953
- feat: wide shape for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/954
- feat: wide shape for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/955
- feat: -rebuild and -filled knobs of the wide shape for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/956
- feat: -rebuild and -filled knobs of the wide shape for Dart and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/957
- feat: the wrap shape of the scale generator, with -levels, for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/958
- feat: wrap shape of the scale generator for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/960
- feat: -wrap-arg wide, the wrap shape with a wide request, for Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/961
- feat: -wrap-arg wide, the wrap shape with a wide request, for Dart and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/962
### Bug Fixes
- fix: cap -n times -filled, keep deep wide.go gofmt, knob flag help by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/963
### Other changes
- feat: bigdep shape table, -api option, meta fields by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/947
- feat: bigdep for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/950
- feat: bigdep for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/951
- docs: SPEC §9 for bigdep by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/952
- feat: wrap shape of the scale generator for Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/959

## [v0.54.0](https://github.com/yagihash/rivus-bench/compare/v0.53.0...v0.54.0) - 2026-12-19

### Other changes
- feat: Dart yield* of a field-held stream and iterable, clearer SPEC sentence by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/945

## [v0.53.0](https://github.com/yagihash/rivus-bench/compare/v0.52.0...v0.53.0) - 2026-12-19

### Dependencies
- chore(deps): replace actions/attest-build-provenance action with actions/attest v4.2.2 by @renovate[bot] in https://github.com/yagihash/rivus-bench/pull/935
- chore(deps): update yagihash/actions action to v0.4.0 by @renovate[bot] in https://github.com/yagihash/rivus-bench/pull/940
### Other changes
- chore(renovate): ignore the generated fixtures by @yagihash in https://github.com/yagihash/rivus-bench/pull/934
- ci: move check-actions-security to v0.4.0 (arbitre) by @yagihash in https://github.com/yagihash/rivus-bench/pull/941
- Remove cicd-sensor/cicd-sensor-action by @yagihash in https://github.com/yagihash/rivus-bench/pull/942
- ci: let PUMI_SMALL_RUNNER move the gate jobs to the pumi runners by @yagihash in https://github.com/yagihash/rivus-bench/pull/943
- feat(dart): add call-edge rows for yield* of a held stream or iterable by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/944

## [v0.52.0](https://github.com/yagihash/rivus-bench/compare/v0.51.0...v0.52.0) - 2026-12-18

### Other changes
- feat(axes): lookup through a std predicate function (pred-find, pred-filter, pred-named) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/929
- feat(axes): overwrite after passing a reference (fmt-cond, fmt-copy, fn-cond, len-cond, noref-cond) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/930
- fix: un-bend Rust BufWriter rows and Dart lookup--fifo; follow-ups (BEND-b) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/932
- feat(stdlib): the mark neutralised ["xss"], checked on five characters by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/933

## [v0.51.0](https://github.com/yagihash/rivus-bench/compare/v0.50.0...v0.51.0) - 2026-12-18

### Features
- feat(combos): try context set infra and the Go try contexts (TRY-a) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/906
- feat(combos): Dart try contexts (TRY-a) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/907
- feat(combos): Rust try contexts, ? and catch_unwind (TRY-a) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/908
- feat(axes): sink_in decls, a sink in a decl'd method the flow reaches by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/921
- feat(axes): dyn axis for Go, a method called on a value from a std container by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/922
- feat(axes): dyn axis for Dart, a method called on a value from a zone or Expando by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/923
- feat(axes): dyn axis for Rust, a trait method called on a value from Box<dyn Any> by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/924
- feat: buffered-writer rows in the stdlib format kind by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/925
- feat: HTML pass and neutralised reason for stdlib rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/926
- feat: escaping and JSON rows in the stdlib encoding kind by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/927
### Other changes
- feat: axes pairs for an element written and then read through another reference (combo--elem-alias-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/898
- feat: axes pairs for an element wrapped in an Option, Result or Future (field--wrap-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/899
- feat: axes pairs for an async body that reads fields of two arguments (field--async-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/901
- fix: per-template imports for Go axes; iter.Pull in index--param-next-* by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/902
- feat(programs): container-element shapes 1 and 2 in repo (CE-P 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/903
- feat(programs): handler table and item-map shapes in router and cfgreader (CE-P 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/904
- feat(programs): write-into-taken-element shape in pipeline (CE-P 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/905
- fix: read a call through a parenthesised method chain on a closure field in the Rust resolver by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/909
- feat(stdlib): temp-file name against contents (strings kind) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/910
- feat(axes): closure chain in a function-value field (closure--chain-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/911
- feat(axes): a failure value that carries the source, passed up to the sink (branch--fail-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/912
- feat(combos): the xmod contexts xmod-deep and xmod-method for Go and Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/913
- feat(combos): the Rust cells of xmod-deep and xmod-method by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/914
- fix: index--param-next-* use defer stop() (BEND-a 1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/915
- fix: Rust try templates in natural shape; resolver reads the nearest binding (BEND-a 2, 7, 8) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/916
- fix: Dart try templates return the result; table-find binds a local (BEND-a 3, 4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/917
- fix: Go field--wrap-option takes a pointer that can be nil (BEND-a 5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/918
- fix: stdlib temp-file rows are unique per process and guard the temp-name format (BEND-a 6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/919
- docs: SPEC §11 separators, unobserved listed kinds and Go async-later (BEND-a 9) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/920
- fix(axes): Go dyn variants store the implementation directly; SPEC §11 dyn docs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/928

## [v0.50.0](https://github.com/yagihash/rivus-bench/compare/v0.49.0...v0.50.0) - 2026-12-17

### Features
- feat: axes pairs for container elements that nest structs and lists (field--nest-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/890
- feat: axes pairs for map values that are structs or lists (field/index--mapval-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/891
### Other changes
- feat: axes pairs for struct containers copied or added to by a function, and for ways of taking an element (CE-a) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/888
- fix: take-skip controls skip past the source (index--take-skip) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/892
- feat: axes pairs for a write through a taken element and a read after reordering (index--write-*, index--move-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/893
- feat: axes pairs for a handler table, a list of (name, function value) (branch--table-*) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/894
- chore: renew the Rust input hashes after the resolver change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/896
- fix: read a Rust call through a local bound to a call result by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/895
- feat: add branch--table-find in Go, Dart and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/897

## [v0.49.0](https://github.com/yagihash/rivus-bench/compare/v0.48.0...v0.49.0) - 2026-12-17

### Other changes
- feat: mark the plugins dead-branch controls data_dependent; SPEC splits static and observed by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/885
- feat: axes pairs reading a slice parameter via for/first/get/next by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/887

## [v0.48.0](https://github.com/yagihash/rivus-bench/compare/v0.47.0...v0.48.0) - 2026-12-16

### Features
- feat: add the Dart memfs holdout program, stack A (G31-T4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/877
- feat: add the snap, mount and journal layers to the Dart memfs program, stack B (G31-T4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/878
- feat: add the report layer and finish the 100 rows of the Dart memfs program, stack C (G31-T4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/879
- feat: add the Rust memfs holdout program, stack A (G31-T9) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/881
- feat: add the snap, mount and journal layers to the Rust memfs program, stack B (G31-T10) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/882
- feat: add the report layer and finish the 100 rows of the Rust memfs program, stack C (G31-T11) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/883
### Other changes
- test: check the programs parts against the _meta holdouts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/884

## [v0.47.0](https://github.com/yagihash/rivus-bench/compare/v0.46.0...v0.47.0) - 2026-12-16

### Features
- feat: add the Go memfs holdout program, stack A by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/874
- feat: add the snap, mount and journal layers to Go memfs, stack B by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/875
- feat: add the report layer and finish the Go memfs rows, stack C by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/876
### Other changes
- ci: programs_mode has one part for each holdout program plus rest (G31-T2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/872

## [v0.46.0](https://github.com/yagihash/rivus-bench/compare/v0.45.0...v0.46.0) - 2026-12-16

### Bug Fixes
- fix: accept raw identifiers and leading-bar match arms in the Rust guard by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/859
- fix: un-bend Rust codegen shapes (unused b, int clone, head order) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/865
### Other changes
- fix: read indexed path calls (hs[0].f)( in the Rust resolver by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/857
- feat: model a shared macro_rules! in the Rust resolver by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/860
- feat: resolve a call through a metavariable in the Rust resolver by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/861
- fix: write the Rust macro-item fixtures as one shared macro by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/862
- fix: un-bend Rust format--derive to write! (G30-T6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/863
- refactor: limit the probe-file rename to probes and share the Rust dev profile by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/864
- fix: harden the Rust resolver's macro and value-call readers by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/866
- fix: read a repetition in the Rust macro model and restore it in def_names! by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/867
- fix: rust.sh header and log, codegen boundary errors by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/868
- ci: shard the dart job in 2 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/869
- chore: xmod profile cut, shared probe rename, shard arg checks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/870
- feat: also_axes accepts depth, combo and alias (G31-T1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/871

## [v0.45.0](https://github.com/yagihash/rivus-bench/compare/v0.44.0...v0.45.0) - 2026-12-15

### Other changes
- feat: codegen-rust derive cells for passthru, call and accessor by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/846
- feat: codegen-rust derive cells for copy, format and encode by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/847
- feat: codegen-rust derive cells for decode, dispatch and table by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/848
- docs: codegen set in SPEC and README by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/850
- test: Go codegen table equals generator; -no-todo with -set by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/851
- ci: shard the go tests in 2 and combos-dyn-dart in 3 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/852
- fix: put the codegen shapes back into their natural form by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/853
- fix: small fixes from the G29 reviews (tests, comments, boundary checks) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/854
- ci: retake the arch fixtures whose hash moved before -verify-inputs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/855
- fix: resolver and hash hygiene for the Rust harness by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/856

## [v0.44.0](https://github.com/yagihash/rivus-bench/compare/v0.43.0...v0.44.0) - 2026-12-15

### Features
- feat: codegen-go generator and the passthru, call, accessor and copy shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/834
- feat: codegen-go format, encode and decode shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/837
- feat: codegen-go dispatch and table shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/836
- feat: codegen-rust macro-rules, macro-collapse (passthru, call, accessor, copy) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/843
- feat: codegen-rust format, encode, decode, dispatch, nested by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/844
### Bug Fixes
- fix: read Dart part files for derived calls; check gen names and Go generator input by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/842
### Other changes
- feat: add the alias axis (local, call, held, field) to the axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/827
- docs: describe the G28 axes in SPEC §11 and the README by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/829
- fix: give elel-N N container levels; make duplicate Go alias cells n/a by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/830
- feat: add the codegen package: plan, tables, generator (G29 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/831
- feat: take the codegen truth (G29 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/832
- feat: codegen cells, truth-diff kinds and CI jobs (G29 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/833
- feat: codegen-dart passthru, call, accessor and copy shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/838
- feat: codegen-dart format, encode and decode shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/839
- feat: codegen-dart dispatch and table shapes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/840
- fix: dart depth--cap-3 passes the depth as a parameter; axes docs nits by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/841
- feat: codegen-rust macro-item cells and table--macro-item by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/845

## [v0.43.0](https://github.com/yagihash/rivus-bench/compare/v0.42.0...v0.43.0) - 2026-12-15

### Other changes
- fix: take checks name what differs and fail instead of skipping by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/792
- fix(flow): Rust meaning rows whose predicate could not show a flow by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/794
- fix: scope Rust value-call matches to their function and cache regexps by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/795
- fix: scope reflect values, split Dart files once, read prefixed Function.apply by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/796
- fix: fail when a Dart fixture shadows a type; pin missed fn-pointer arm by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/797
- fix(stdlib): make accidental controls honest, decode UTF-8 bytes, drop a duplicate row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/798
- fix: truthdiff fallback paths, tree key, and a check for unknown reasons by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/799
- chore(harness): clean up coverage, combos, axes follow-ups by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/800
- fix(scale): refuse edited program dirs, report an empty -only, share the dispatch rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/801
- chore(harness): programs take and reaches cleanups, guarded explicit flows documented by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/803
- feat(scale): record pkgs and the package and import-edge counts in meta.json by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/802
- docs: SPEC row-id table, kinds, operands and stale comments (G27-11) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/807
- chore(harness): small test fixes and repeated-rule checks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/806
- chore(ci): script fixes, gofmt and _meta pin checks, smoke helper (G27-9 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/804
- ci: third Dart async shard, PR-size warning, filters, tagpr test (G27-9 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/805
- refactor: one pkg-cell check, tree fallback paths, no-todo check and driver run by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/808
- fix: Merge reports a broken truth file; tidy the combos generators and tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/809
- fix: review follow-ups of the G27 PRs (truth resolvers, truthdiff, scale) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/810
- fix: name the reason of the 11 unknown truth rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/811
- docs: close the open review nits of the G27 PRs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/813
- fix: truthdiff and SPEC follow-ups from the backlog (G27-FIX-3, 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/814
- fix(programs): generator checks from the backlog (G27-FIX-3, 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/815
- fix(truth): listenerSite file and CheckDerived text (G27-FIX-3, 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/816
- ci: run truth-diff -check-reasons on pull requests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/812
- feat: add the depth axis (field chains) to the Go axes set by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/817
- feat: add the depth axis (field chains) to the Dart and Rust axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/818
- feat: add the depth axis (containers of containers, pointers) to the axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/819
- feat: add the depth axis (closure capture chains, mixed paths) to the axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/820
- feat: add the depth axis (shallow write, deep read path) to the axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/821
- fix: read every Truth-Reason trailer of a PR; stable fakes error; pin check test by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/822
- chore(claude): truth-reason rule for squash and rebase merges by @yagihash in https://github.com/yagihash/rivus-bench/pull/823
- feat: add the combo axis (key vs value, element closure capture, instance field) to the axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/824
- feat: add the combo axis (writes through a reference held by an element or a map entry) to the axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/825
- feat: add the lookup axis (scan, find, map, miss, fifo, constkey) to the axes sets by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/826

## [v0.42.0](https://github.com/yagihash/rivus-bench/compare/v0.41.0...v0.42.0) - 2026-12-14

### Other changes
- feat: scan expression-bodied functions and closures for the take wrapper by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/784
- feat: wrap expression-bodied Dart functions in the programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/785
- feat: wrap expression-bodied Rust closures in the programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/786
- docs: record the shapes the language forces in SPEC by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/788
- docs: fix wording of the forced-shapes table in SPEC by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/789
- fix: claim sync-star-iterate only for sync* callees by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/790
- feat: call the Cache constructor in the Dart docsearch program by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/791

## [v0.41.0](https://github.com/yagihash/rivus-bench/compare/v0.40.0...v0.41.0) - 2026-12-14

### Other changes
- ci: run only the affected languages' jobs on pull requests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/775
- feat: read an untyped let of a function value as a call of a value (Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/776
- feat: untyped let of a function value in docsearch and axes closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/777
- chore(programs): fix the TestCheckAlsoAxes comment; spot-check of the lookup marks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/779
- fix: find a Dart tear-off named in another library than the call by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/780
- feat: name the Dart docsearch cache tear-off in main by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/781
- fix: tell a Dart for-in iterable from an SDK callback in the take by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/782
- feat: write the Dart combos for-in over the call, not a hoisted local by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/783

## [v0.40.0](https://github.com/yagihash/rivus-bench/compare/v0.39.0...v0.40.0) - 2026-12-14

### Features
- feat(programs): also_axes ["lookup"] on controls that need key lookup by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/760
- feat: add the docsearch program to Dart (stack A) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/761
- feat: add the report layer and 100 rows to the Dart docsearch program (stack C) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/763
- feat: add the docsearch program to Rust (stack A: model, text, index, feed) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/766
- feat: add rank and query to the Rust docsearch program (stack B) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/767
### Other changes
- feat(programs): data_dependent mark on controls whose branch is decided by run-time data by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/758
- feat: add rank and query to the Dart docsearch program (stack B) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/762
- chore: small cleanups in harness/programs from reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/764
- chore: small script and coverage test cleanups from reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/765
- feat: add the report layer and 100 rows to the Rust docsearch program (stack C) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/768
- perf(ci): build the Rust programs driver optimized, with overflow checks on by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/769
- feat(harness): take Dart closures with parameters in the programs take by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/770
- feat: make the Dart docsearch scorers and labellers real closures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/771
- fix: comment the docsearch scenario assumptions, use Box for Rust scorers, cap the rusttake timeout by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/772
- chore: small cleanups from G25 reviews (also_axes check, comments, closureRE limit, rustcArgs doc) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/773
- test: put the a4 source marker in TestCheckAlsoAxes; darttake timeout comment states the rule by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/774

## [v0.39.0](https://github.com/yagihash/rivus-bench/compare/v0.38.0...v0.39.0) - 2026-12-13

### Features
- feat: mark combos cells of asm! fixtures with arch by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/748
- feat: add docsearch to Go programs (stack A: model, text, index, feed) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/749
- feat: add the rank and query layers to the Go docsearch program by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/750
- feat: add the report layer and 100 rows to the Go docsearch program (stack C) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/751
### Other changes
- ci: split combos-async-rust into 3 shards by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/743
- feat: mark value-dependent control rows of combos by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/744
- feat: mark value-dependent control rows of programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/745
- feat: add four control reasons, distinct_pairs and the holdout mark to programs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/747
- feat: remove the empty-method boilerplate of the Go docsearch effects (G25-4b, 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/752
- feat: make every control of the Go docsearch a control of its own axis (G25-4b, 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/753
- feat: reshape the flows of the Go docsearch to meet the plan (G25-4b, 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/754
- ci: keep truth-describing perf meta keys as a minor reason; reject unknown rust.sh combos parts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/755
- fix: judge a value inside a count loop explicit and check none stdlib entries by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/756
- test: pin the arch of asm combos cells in the coverage tests by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/757

## [v0.38.0](https://github.com/yagihash/rivus-bench/compare/v0.37.0...v0.38.0) - 2026-12-12

### Other changes
- fix(stdlib): implicit flows decided only by comparing the source (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/738
- fix(stdlib): implicit flows decided only by comparing the source (Dart) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/739
- fix(stdlib): implicit flows decided only by comparing the source (Rust) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/740

## [v0.37.0](https://github.com/yagihash/rivus-bench/compare/v0.36.0...v0.37.0) - 2026-12-11

### Other changes
- fix(ci): release-version.sh counts fields-only truth-diff as a truth change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/732
- fix(programs): control reasons that give the wrong axis (reqhandler, eventbus, router) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/733
- fix(truthdiff): axis and shared_pair are fields-class changes, not verdicts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/731
- fix(axes): Dart axes calls truth records constructor calls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/735
- fix(harness): check axes cells under --no-todo, restore hiddenunicode cases by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/736
- fix(programs): make the explicit-flow check of reaches exact by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/737

## [v0.36.0](https://github.com/yagihash/rivus-bench/compare/v0.35.0...v0.36.0) - 2026-12-11

### Features
- feat(axes): table schema and fixture generator by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/719
- feat(axes): Go ctx axis take, pair check, axes-go job by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/720
- feat(axes): axes coverage cells, truth-diff kinds, SPEC by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/721
### Other changes
- feat(axes): Go axes field, index and recv by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/723
- feat(axes): Go axes alloc, overwrite, branch and closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/724
- feat(axes): Dart axes wiring, axes-dart job, ctx and field by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/725
- feat(axes): Dart axes index, recv and alloc by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/726
- feat(axes): Dart axes overwrite, branch and closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/727
- feat(axes): Rust wiring, the axes-rust job, and the ctx and field axes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/728
- feat(axes): the index, recv and alloc axes for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/729
- feat(axes): the overwrite, branch and closure axes for Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/730

## [v0.35.0](https://github.com/yagihash/rivus-bench/compare/v0.34.0...v0.35.0) - 2026-12-11

### Features
- feat(programs): axis and shared_pair on program controls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/718
### Other changes
- chore(deps): Go toolchain go1.27.5 (security), with the Go truth checked by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/716

## [v0.34.0](https://github.com/yagihash/rivus-bench/compare/v0.33.0...v0.34.0) - 2026-12-11

### Other changes
- feat(combos): G23-T5 nest contexts for Dart and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/713
- docs: how x86_64-only Rust rows (asm!) are taken on CI by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/715

## [v0.33.0](https://github.com/yagihash/rivus-bench/compare/v0.32.0...v0.33.0) - 2026-12-11

### Features
- feat(combos): G23-T1 nest tree and Go nest contexts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/710
- feat(combos): G23-T3 Dart mixin context by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/712
### Other changes
- docs(coverage): dyn section names the Dart and Rust contexts too by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/705
- feat(syntax): Dart mixin-application rows (mixin-on, mixin-twice) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/707
- feat(combos): G23-T1 nest set in harness/truth and -set combos-nest by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/708
- feat(combos): G23-T1 composer of nested context templates by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/709
- feat(combos): G23-T2 Rust static dispatch contexts (bound, impl-arg, impl-ret) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/711

## [v0.32.0](https://github.com/yagihash/rivus-bench/compare/v0.31.0...v0.32.0) - 2026-12-11

### Other changes
- feat(combos): Rust any-downcast context, closure form (G22-T5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/700
- feat(combos): Rust any-method context, struct and method form (G22-T5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/701
- fix(truthdiff): pair moved combo calls rows by a stable key, not shape and rank by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/704

## [v0.31.0](https://github.com/yagihash/rivus-bench/compare/v0.30.0...v0.31.0) - 2026-12-10

### Features
- feat(combos): Dart dyn contexts dynamic-call, dynamic-fn, fn-apply (G22-T3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/698
### Other changes
- feat(combos): dyn context set infra and combos-dyn-go job (G22-T2 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/694
- feat(combos): Go dyn contexts reflect-call, -method, -index (G22-T2 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/695
- feat(coverage): matrix of the dyn contexts (G22-T2 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/696
- feat(combos): Dart listen-async context (default StreamController) (G22-T4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/699

## [v0.30.0](https://github.com/yagihash/rivus-bench/compare/v0.29.0...v0.30.0) - 2026-12-10

### Other changes
- feat(programs): Rust eventbus, repo and plugins call closures directly by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/687
- feat(programs): Rust pipeline calls the stage closure directly by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/689
- fix(truthdiff): coverage cell changes take the Truth-Reason of the PR that changed the fixture's rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/690
- feat(truth): G22-T1 resolve reflect.Value.Call as via_entry by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/691
- feat(truth): G22-T1 resolve Function.apply as via_entry, pin dynamic calls explicit by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/692
- feat(truth): G22-T1 site of a default-StreamController listener, check Rust downcast calls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/693

## [v0.29.0](https://github.com/yagihash/rivus-bench/compare/v0.28.0...v0.29.0) - 2026-12-10

### Other changes
- fix(truth): read the parameters of a closure as bound heads in the Rust resolver by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/684
- feat(programs): restore the Rust router to the Go and Dart shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/685

## [v0.28.0](https://github.com/yagihash/rivus-bench/compare/v0.27.0...v0.28.0) - 2026-12-10

### Other changes
- fix(truthdiff): grown coverage cells read as new-variant by rule by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/682
- feat(truth): Rust resolver reads closure-valued calls as explicit by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/680
- feat(truth): Rust call-expr variants for loop-variable, field and element calls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/681

## [v0.27.0](https://github.com/yagihash/rivus-bench/compare/v0.26.0...v0.27.0) - 2026-12-10

### Other changes
- fix(stdlib): Rust todo cells for callbacks not yet taken; reasons.json reads grown coverage cells as new-variant by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/675
- ci: split the go job into tests and truth takes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/674
- perf(truth): Rust input hash per fixture: groups, std entries by name, lookup guard by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/677
- ci: audit sample of the Rust input hash by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/678
- feat(stdlib): Rust rows for entry-and-modify, retain, find, any, position by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/679

## [v0.26.0](https://github.com/yagihash/rivus-bench/compare/v0.25.0...v0.26.0) - 2026-12-10

### Features
- feat(stdlib): Rust Vec, HashMap, BTreeMap and map-value-write rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/670
- feat(stdlib): Rust from_utf8 rows of bytes from outside by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/671
### Other changes
- feat(stdlib): G20-T4 element-write rows for slice, List and Vec in 3 languages by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/673

## [v0.25.0](https://github.com/yagihash/rivus-bench/compare/v0.24.0...v0.25.0) - 2026-12-10

### Features
- feat(stdlib): mark std flow rows that depend on the source value by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/654
- feat(programs): router program in Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/657
- feat(programs): router program in Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/658
- feat(programs): repo program in Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/661
- feat(stdlib): collections kind in Go, slices rows, stdlib CI shards by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/663
- feat(stdlib): Go closure and maps rows, implicit_calls of stdlib entries by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/664
- feat(stdlib): Go map-value-write and json outside rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/665
- feat(stdlib): collections kind in Dart, Iterable, List and Set rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/666
- feat(stdlib): Dart closure, Map and map-value-write rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/667
- feat(stdlib): Dart jsonDecode and utf8.decode rows from outside by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/668
- feat(stdlib): Rust Iterator rows of the collections kind by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/669
### Other changes
- feat(programs): plugins program in Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/656
- feat(programs): router program in Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/659
- feat(programs): repo program in Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/660
- feat(programs): repo program in Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/662

## [v0.24.0](https://github.com/yagihash/rivus-bench/compare/v0.23.0...v0.24.0) - 2026-12-10

### Features
- feat(programs): plugins program in Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/650

## [v0.23.0](https://github.com/yagihash/rivus-bench/compare/v0.22.0...v0.23.0) - 2026-12-10

### Other changes
- feat(programs): eventbus program in Dart by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/647
- feat(programs): eventbus program in Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/649

## [v0.22.0](https://github.com/yagihash/rivus-bench/compare/v0.21.0...v0.22.0) - 2026-12-09

### Features
- feat(programs): accept async contexts and edges, take async programs 3 times by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/644
- feat(programs): eventbus program in Go by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/646
### Other changes
- ci: shard combos-async-dart into 2 like Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/642
- ci: programs-<lang> jobs, programs SPEC for async contexts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/645

## [v0.21.0](https://github.com/yagihash/rivus-bench/compare/v0.20.0...v0.21.0) - 2026-12-09

### Features
- feat(combos): Rust thread, mpsc, scope contexts, argument direction (G18-RUST-ARG) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/639
### Other changes
- feat(combos): Rust thread contexts, return direction (G18-RUST-RET) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/641

## [v0.20.0](https://github.com/yagihash/rivus-bench/compare/v0.19.0...v0.20.0) - 2026-12-09

### Features
- feat(combos): Go go, chan, wg contexts, argument direction (G18-GO-ARG) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/636
- feat(combos): Go concurrent contexts, return direction (G18-GO-RET) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/637
### Other changes
- feat(truth): take-truth -j / RIVUS_BENCH_JOBS to limit workers by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/634
- perf(truth): -buildvcs=false on harness go builds; local default of 4 take workers by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/638

## [v0.19.0](https://github.com/yagihash/rivus-bench/compare/v0.18.0...v0.19.0) - 2026-12-09

### Features
- feat(combos): Dart await, then, listen, awaitfor contexts (G18-DART-ARG) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/632
- feat(combos): Dart async contexts, return direction (G18-DART-RET) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/633
### Other changes
- feat(tagpr): request a review from yagihash after the release PR by @yagihash in https://github.com/yagihash/rivus-bench/pull/628
- feat(combos): async context machinery, CI jobs and SPEC (G18-T1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/630
- feat(truth,coverage): 3-run determinism check for async fixtures (G18-T2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/631

## [v0.18.0](https://github.com/yagihash/rivus-bench/compare/v0.17.0...v0.18.0) - 2026-12-09

### Features
- feat(combos): Rust xmod context across workspace crates, E and C reps (G17-RUST 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/624
- feat(combos): the Go xmod take and truth (G17-GO 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/621
- feat(combos): the Go xwork context with a go.work (G17-GO 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/625
- feat(combos): Dart xmod truth across packages (G17-DART 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/623
### Other changes
- feat(combos): the xmod context's plumbing, CI jobs and SPEC rows (G17-T1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/616
- feat(combos): Rust xmod generator, workspace of app and lib (G17-RUST 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/622
- feat(combos): generate the Dart xmod fixtures (G17-DART 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/618
- feat(combos): take the Dart xmod fixtures (G17-DART 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/620
- feat(combos): the Go xmod generator, app and lib modules (G17-GO 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/619
- fix(coverage): the Rust xmod todo cells show their reason (G17-CHECK F1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/626
- fix(truthdiff): G17 xmod and xwork rows are new-variant, not new-program by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/627

## [v0.17.0](https://github.com/yagihash/rivus-bench/compare/v0.16.0...v0.17.0) - 2026-12-09

### Features
- feat(stdlib): Rust strings (G16-RUST-1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/608
- feat(stdlib): Rust format (G16-RUST-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/610
- feat(stdlib): Rust encoding (G16-RUST-3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/611
### Other changes
- feat(stdlib): Rust errors (G16-RUST-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/612
- docs: the stdlib rules in docs/SPEC.md (G16-DOC) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/613
- ci: log the peak memory and wall time of each combos take batch by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/614
- fix(stdlib): no calls truth for the stdlib tree (std calls are not observable) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/615

## [v0.16.0](https://github.com/yagihash/rivus-bench/compare/v0.15.0...v0.16.0) - 2026-12-09

### Features
- feat(stdlib): Dart strings (G16-DART-1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/602
- feat(stdlib): Dart encoding (G16-DART-3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/606
- feat(stdlib): Dart errors (G16-DART-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/607
### Other changes
- fix(release): the truth diff of a release compares with the previous version tag, not any tag by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/601
- fix(ci): take the Go combos truth in batches and log each batch by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/604
- feat(stdlib): Dart format (G16-DART-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/605

## [v0.15.0](https://github.com/yagihash/rivus-bench/compare/v0.14.0...v0.15.0) - 2026-12-08

### Features
- feat(stdlib): Go strings (G16-GO-1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/597
- feat(stdlib): Go encoding (G16-GO-3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/599
### Other changes
- docs: G15 check in DESIGN.md §10 (G15-CHECK) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/578
- fix(truthdiff): the coverage kind reads the programs cells (<lang>-prog-<name>) of coverage.json by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/581
- perf(programs): run the Dart source-kind lister once per command by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/580
- docs: G15 check: the user's decisions on the differences, and no hop for one-function rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/582
- docs: docs/SPEC.md, the contract with users (docs clean-up 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/584
- chore(rules): point the truth rules to docs/SPEC.md by @yagihash in https://github.com/yagihash/rivus-bench/pull/586
- docs: how the truth is taken, as package doc comments by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/585
- fix(truthdiff): deterministic row order in rowsOfJSON by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/588
- docs: remove the process documents, re-point references, shorten README by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/589
- feat(stdlib): stdlib tables, gen-stdlib, check-grammar -set stdlib (G16-FMT) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/587
- feat(truthdiff): std-flow and std-calls kinds (G16-TD) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/591
- fix(rows): the reason texts point to docs/SPEC.md instead of the removed DESIGN.md by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/590
- feat(truth): carry class and take-truth -set stdlib, Go driver (G16-RUN) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/592
- feat(coverage): the stdlib coverage matrix (G16-COV) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/593
- feat(truth): take-truth -set stdlib, Dart driver (G16-RUN-DART) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/595
- feat(truth): take-truth -set stdlib, Rust driver (G16-RUN-RUST) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/596
- feat(stdlib): Go format (G16-GO-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/598
- fix(grammar): no literal no-break space in the Rust testdata; a test that rejects hidden Unicode by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/594
- feat(stdlib): Go errors (G16-GO-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/600

## [v0.14.0](https://github.com/yagihash/rivus-bench/compare/v0.13.0...v0.14.0) - 2026-12-08

### Features
- feat(programs): Go fakes and the reqhandler skeleton (G15-GO-1, 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/553
- feat(programs): Go reqhandler with the Go fakes (G15-GO-1, 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/556
- feat(programs): Go cfgreader (G15-GO-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/560
- feat(programs): Go eventloop (G15-GO-3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/559
- feat(programs): Dart fakes and the reqhandler skeleton (G15-DART-1, 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/562
- feat(programs): Dart reqhandler with the Dart fakes (G15-DART-1, 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/563
- feat(programs): Dart eventloop (G15-DART-3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/567
- feat(programs): Dart pipeline (G15-DART-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/569
- feat(programs): Rust fakes and reqhandler skeleton (G15-RUST-1, 1/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/564
- feat(programs): Dart cfgreader (G15-DART-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/568
- feat(programs): Rust reqhandler (G15-RUST-1, 2/2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/565
- feat(programs): Go pipeline (G15-GO-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/561
- feat(programs): Rust cfgreader (G15-RUST-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/574
- feat(programs): Rust eventloop (G15-RUST-3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/573
- feat(programs): Rust pipeline (G15-RUST-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/575
### Bug Fixes
- fix(programs): hops keep every callee of a call site and name the one the row's path takes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/570
- fix(programs): name the svc callee in the Rust reqhandler reach table by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/572
### Other changes
- fix(truthdiff): count a newly filled coverage cell as added, not as a verdict change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/542
- docs(ci): which steps of the go job grew since G13, and the candidate fixes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/543
- docs: G14 check in DESIGN.md §10 (G14-CHECK) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/541
- ci: build the harness once in scripts/ci instead of go run by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/545
- test(truthdiff): whole-tree tests share one read or read one language by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/546
- docs: G15 plan (realistic synthetic programs per language) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/547
- feat(programs): program templates, reach table and gen-programs (G15-FMT) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/549
- feat(truthdiff): prog-flow and prog-calls kinds and programs coverage ids (G15-TD) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/550
- ci: combos-<lang> path filters include programs/<lang> and templates/<lang>/programs (G15) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/548
- feat(coverage): the Programs (G15) section in COVERAGE.md, coverage.json and the site (G15-COV) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/551
- feat(truth): several-source reach check, take-truth -set programs (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/552
- feat(rt): Dart runtime part for programs (G15-RUN-DART 1/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/554
- refactor(truth): share the programs take in ptake (G15-RUN-DART 2/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/555
- feat(truth): take-truth -set programs, Dart driver (G15-RUN-DART 3/3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/557
- feat(truth): take-truth -set programs, Rust driver (G15-RUN-RUST) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/558
- fix(coverage): a program with no template in a language is not_built, not todo by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/566
- fix(programs): Dart pipeline names the callee at multi-callee hop sites by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/576
- docs: synthetic programs (G15) in DESIGN.md and README by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/577
- fix(truth): Go resolver: a call through a func-typed field is explicit, not implicit tostring by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/571

## [v0.13.0](https://github.com/yagihash/rivus-bench/compare/v0.12.0...v0.13.0) - 2026-12-08

### Features
- feat(combos): Rust return direction, in-file contexts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/537
- feat(combos): Rust return direction, file and pkg contexts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/538
### Other changes
- fix(combos): Dart for-in hoist reports a skipped callee, package-level regexp, stale comment by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/532
- fix(coverage): a return-direction cell is template only when its context has a ret template by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/533
- refactor(combos): Go and Dart generator tidy-ups from #525/#526 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/535
- fix(coverage): check-grammar --no-todo covers return cells, vanished return contexts fail, site shows not_built by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/536
- refactor(ci): one batching helper for the combos and combos-ret takes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/539
- fix(combos): Rust string combos keep the control of the 4 loop fixtures, and shared decls take the int type explicitly by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/540

## [v0.12.0](https://github.com/yagihash/rivus-bench/compare/v0.11.0...v0.12.0) - 2026-12-08

### Features
- feat(combos): Rust string combos (G13-STR-RUST) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/527
- feat(combos): Dart return direction, in-file contexts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/530
- feat(combos): Dart return direction, file and pkg contexts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/531
### Other changes
- refactor(combos): Rust generator takes a direction struct (argument direction only) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/529

## [v0.11.0](https://github.com/yagihash/rivus-bench/compare/v0.10.0...v0.11.0) - 2026-12-08

### Other changes
- ci: combos-<lang> path filters list the meaning templates and the language truth by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/520
- feat(combos): Go, the return direction (7 contexts) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/523
- feat(combos): Go, the return direction (file and pkg) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/524
- refactor(combos): Go generator takes one direction struct instead of if-ret branches; drop the pkgImports wrapper by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/525
- refactor(combos): Dart generator takes a direction struct (argument direction only) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/526

## [v0.10.0](https://github.com/yagihash/rivus-bench/compare/v0.9.0...v0.10.0) - 2026-12-08

### Features
- feat(combos): Dart string combos (G13-STR-DART) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/521
### Other changes
- fix(truthdiff): name the reason of :ret coverage cells by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/518
- test(combos): string-path and patch-driver tests, reject -dir ret with -type string, guard the G14 site heading by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/517

## [v0.9.0](https://github.com/yagihash/rivus-bench/compare/v0.8.0...v0.9.0) - 2026-12-08

### Features
- feat(combos): Go string combos (G13-STR-GO) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/510
### Bug Fixes
- fix(truth): write combos/<lang>/_meta.json for Go and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/504
- fix(truthdiff): name the reason of combos coverage cell rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/505
### Other changes
- docs: G12 follow-up 6: the release bodies of the G13 releases are readable by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/507
- feat(combos): string-typed representatives (G13-STR-CORE) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/508
- docs: G14 plan (docs/G14-PLAN.md): return-direction combos, sink-to-return rewrite, contexts, row ids, estimates, task list by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/509
- feat(combos): the sink-to-return rewrite (forms T, V, X) and the return-direction generator core by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/512
- feat(truthdiff): combo-ret-flow, combo-ret-calls and :ret coverage ids (G14-TD) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/511
- feat(coverage): the return-direction matrix in COVERAGE.md and coverage.json (G14-COV) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/513
- feat(truth): take-truth -set combos-ret, the dir field, the return-result hop (G14-TRUTH) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/514
- docs: the return direction (G14) in DESIGN.md and README by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/515
- fix(truthdiff): return readers read only truth dirs, a plain guard helper, -set error names combos-ret by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/516

## [v0.8.0](https://github.com/yagihash/rivus-bench/compare/v0.7.0...v0.8.0) - 2026-12-07

### Features
- feat(combos): Rust, seven in-file contexts (G13-RUST-1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/493
- feat(combos): Rust, the file and pkg contexts (G13-RUST-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/498
- fix(rt): Rust spawn sites keep their file, so the thread combos leave todo by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/502
### Bug Fixes
- fix(truth): Rust resolver reads a multi-line function-pointer binding by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/492
- fix(combos): Rust async combos carry block_on and Yield by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/501
### Other changes
- refactor(combos): combos core follow-ups by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/495
- refactor(combos): Dart generator follow-ups (file pieces, real probe file name, for-in hoist, rt.dart paths) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/496
- fix(release): say the trim note once in the release notes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/497
- refactor(combos): Rust generator unit tests and a shared todo/na reader by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/500
- feat(table): check-grammar --no-todo fails on a todo context cell of the combos (G13 guard) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/499
- docs: G13 check in DESIGN.md §10 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/503

## [v0.7.0](https://github.com/yagihash/rivus-bench/compare/v0.6.0...v0.7.0) - 2026-12-07

### Features
- feat(combos): flow_implicit_calls; 21 Dart combos leave todo by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/482
### Bug Fixes
- fix(combos): Dart yield-star combos: bind the for-in iterable to a typed local by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/484
### Other changes
- fix(truth): Rust resolver for context bodies and all kinds for combos by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/485
- fix(combos): Dart lazy-initializer n/a cells give a language reason, not the harness's fresh_process limit by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/486
- refactor(combos): Go generator follow-ups (driver patch, stdImports error, real probe path, subpackages) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/488
- feat(harness): warn when the local toolchain differs from _meta.json by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/487
- docs: G13-PLAN and G12 check fixes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/490
- feat(coverage): contexts from combos.Contexts, untagged truth rows as errors, flow_implicit_calls column by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/489
- docs: following new stable language releases (LATEST-STABLE.md) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/491

## [v0.6.0](https://github.com/yagihash/rivus-bench/compare/v0.5.2...v0.6.0) - 2026-12-07

### Features
- feat(combos): Go, seven in-file contexts (G13-GO-1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/473
- feat(combos): Dart, six in-file contexts (G13-DART-1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/477
- feat(combos): Dart, the file and pkg contexts (G13-DART-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/479
- feat(combos): Go, the file and pkg contexts (G13-GO-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/480
### Other changes
- docs: G13 plan (syntax x context combinations) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/465
- feat(combos): the representative rule, reps.json and the gen-combos core (G13-CORE) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/467
- feat(truthdiff): combo-flow, combo-calls and combo coverage rows (G13-TD) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/468
- ci: combos jobs per language (G13-CI-JOBS) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/469
- feat(coverage): Contexts section, coverage.json combos, site matrix (G13-COV) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/471
- feat(truth): take-truth of a combos set, calls from the flow runs (Go) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/470
- feat(truth): combos for Dart (calls from the flow runs, wrapping of other files) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/472
- feat(truth): combos for Rust (calls from flow runs, other files, ext crate) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/474
- fix(truth): combos takes do not check the base row's implicit calls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/475
- fix(truth): combos takes accept the base row's implicit calls, skip only the not-observed check by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/476
- fix(truth): Rust combos: classify closure calls of other files, and arch rows of the combos set by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/478
- docs: combos in DESIGN.md and README (G13-DOC) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/481

## [v0.5.2](https://github.com/yagihash/rivus-bench/compare/v0.5.1...v0.5.2) - 2026-12-07

### Other changes
- ci(release): workflow_dispatch with a tag input for release-notes.yml by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/456
- fix(release): keep the release body under GitHub's 125000-character limit by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/459
- docs: refresh the G12 check in DESIGN.md §10 with the real release bodies by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/460
- fix(release): no release assets (immutable releases); point to truth-diff for the full report by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/461
- docs: bring the G12 check up to date (v0.3.0 block, reverse version check, G13 body-size follow-up) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/462
- ci(release): asset script for the truth-diff; the release body keeps the summary only by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/463
- ci(release): draft release with the truth-diff as attested assets, published by tagpr.yml by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/464

## [v0.5.1](https://github.com/yagihash/rivus-bench/compare/v0.5.0...v0.5.1) - 2026-12-07

### Features
- feat(truthdiff): the tree reader, the row model and the flow diff by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/432
- feat(truthdiff): cfg lines, paired by function name and rank (G12-CFG) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/433
- feat(truthdiff): calls rows, paired by shape and rank (G12-CALLS) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/435
- feat(truthdiff): the bodiless list, _meta.json and the perf programs (G12-LISTS) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/436
- feat(truthdiff): reason classes from structure, PR titles, trailers and reasons.json (G12-REASON) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/438
- feat(truthdiff): Markdown output (G12-MD) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/439
- feat: scripts/release-notes.sh, the truth-diff of a tag for its release body by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/440
- feat(truthdiff): the coverage table rows (G12-COVERAGE) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/437
- feat(truthdiff): the ID rule check (-check-keys), the allow list and its CI step (G12-KEYS) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/444
### Bug Fixes
- fix(truthdiff): CLI, reason and Markdown follow-ups from the G12 reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/441
- fix(truthdiff): reader and pairing follow-ups from the G12 reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/442
- fix(truthdiff): coverage rows set lang, skip truth field by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/446
- fix(truthdiff): review follow-ups for #440, #441, #442 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/445
- fix(truthdiff): refuse -digest with -old/-check-keys/-allow, anchor release title by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/450
- fix(ci): the release-PR version check fails a minor whose truth did not change by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/457
- fix(truthdiff): reasons for coverage and bodiless rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/455
### Other changes
- docs: DESIGN.md §3: derived (static) rows may include calls the run never reaches by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/429
- docs: G12 plan: row keys, ID rule, truth-diff, versions, task list by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/431
- feat(truthdiff): harness truth-diff command and JSON output (G12-CLI) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/434
- ci(release): append the truth-diff to the release body by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/443
- feat(truthdiff): digests, per-kind counts in the release body, and the release-PR version check by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/448
- ci: fetch the release tags in the go job so the real-tag truthdiff tests run by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/447
- chore(claude): rules for truth row keys and truth-change reasons by @yagihash in https://github.com/yagihash/rivus-bench/pull/451
- docs: row keys, the ID rule and truth-diff in DESIGN.md; pinning in README (G12-DOC) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/449
- docs: G12 check in DESIGN.md §10 (G12-CHECK) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/452
- fix: no major version for now: README wording and the release-PR version check by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/453
- fix(truthdiff): count bodiless and meta rows in the lists row of the summary by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/454

## [v0.5.0](https://github.com/yagihash/rivus-bench/compare/v0.4.0...v0.5.0) - 2026-12-06

### Features
- feat(dart): call rows for bodiless constructors, derived statically by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/407
- feat(scale): the scale generator core and gen-scale/check-scale commands by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/409
- feat(scale): the shape tables and the truth rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/410
- feat(scale): G11-DART: the Dart base with callsites by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/411
- feat(scale): G11-DART-A: Dart shapes chain and scc by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/414
- feat(scale): the Go base: support file, lanes, build and run, CI parts by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/413
- feat(scale): G11-RUST: the Rust base with callsites by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/412
- feat(scale): G11-DART-B: Dart shapes dispatch by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/415
- feat(scale): G11-GO-B: Go dispatch shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/420
- feat(scale): G11-RUST-B: Rust dispatch shape by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/419
- feat(scale): G11-DART-C: Dart shapes nest and closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/416
- feat(scale): G11-GO-A: Go shapes chain and scc by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/417
- feat(scale): G11-GO-C: Go shapes nest and closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/421
- feat(scale): -pkgs for Dart (chain and dispatch over many packages) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/422
- feat(scale): G11-RUST-PKGS: Rust -pkgs (chain line, dispatch star) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/423
- feat(scale): G11-GO-PKGS: Go -pkgs (chain as a line, dispatch as a star) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/425
- feat(scale): G11-RUST-C: Rust shapes nest and closure by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/424
### Other changes
- docs: G11 plan (scale generators: shapes, truth, CI, tasks) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/406
- feat(scale): G11-RUST-A: Rust shapes chain and scc by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/418
- docs: G11-DOC: describe the scale generators by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/427
- chore(ci): smoke-build every scale shape at N = 1000 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/426
- docs: G11-CHECK: the G11 check in DESIGN.md §10 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/428

## [v0.4.0](https://github.com/yagihash/rivus-bench/compare/v0.3.1...v0.4.0) - 2026-12-06

### Features
- feat(flow): fresh-process mode for the flow check by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/400
- feat(flow): flow variants for lazy and package-level initializers by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/401
### Other changes
- ci(auto-merge): never auto-merge tagpr's release pull request by @yagihash in https://github.com/yagihash/rivus-bench/pull/402
- docs: refresh the G10 check after the go-job fix and fresh-process rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/404
- docs: G10 check: new int flow rows in v0.3.0, not 'int truth unchanged' by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/405

## [v0.3.1](https://github.com/yagihash/rivus-bench/compare/v0.3.0...v0.3.1) - 2026-12-06

### Other changes
- ci(tagpr): use a ghmint token instead of GITHUB_TOKEN by @yagihash in https://github.com/yagihash/rivus-bench/pull/398

## [v0.3.0](https://github.com/yagihash/rivus-bench/compare/v0.2.0...v0.3.0) - 2026-12-06

### Features
- feat(flow): Dart meaning consistency fixes (G10 cond. 0, D1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/328
- feat(flow): Dart variants that test is, !, catch stack trace, loops and defaults alone by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/332
- feat(rt): string source and sink in the Go and Dart runtimes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/333
- feat(truth): value type field (int/string) on every flow truth row by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/336
- feat(rt): string source and sink in the Rust runtime rt.rs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/338
- feat(table): string_reason on flow rows without a string variant, in COVERAGE.md and check-grammar by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/339
- feat(flow): Go and Dart string variants and the string sink check by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/340
- feat(flow): value-type placeholders, int selector slots and sink_type by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/341
- feat(truth): string variants for Go AssignStmt and Dart VariableDeclarationStatement by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/342
- feat(flow): Dart string variants for the statement kinds (G10-DART-1) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/343
- feat(flow): Rust generator emits string variants and the run check compares Rust string sinks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/344
- feat(flow): Go string variants for statements AssignStmt through ForStmt by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/345
- feat(flow): Go string variants for GoStmt, IfStmt, IncDecStmt, RangeStmt by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/346
- feat(flow): Go string variants for ReturnStmt through TypeSwitchStmt by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/347
- feat(flow): Go string variants or int-only reasons for BinaryExpr, CallExpr by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/348
- feat(flow): Dart string variants for MethodInvocation and NamedArgument by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/349
- feat(flow): Dart string variants for NullAwareElement through SwitchExpression by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/350
- feat(flow): Dart string variants for ThisExpression through FieldFormalParameter by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/351
- feat(flow): Go string variants or int-only reasons for CompositeLit through UnaryExpr, FuncDecl, GenDecl, TypeSpec (G10-GO-3) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/352
- feat(flow): Dart string variants for parameters, declarations, patterns and async (G10-DART-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/353
- feat(flow): Go string variants for the type kinds (G10-GO-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/355
- feat(flow): Go string variants for the trap rows (G10-GO-4) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/356
- feat(flow): Go string variants for the former ask rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/362
- feat(flow): Dart string variants for AdjacentStrings to AssignmentExpression (G10-DART-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/357
- feat(flow): Dart string variants for BinaryExpression to FunctionExpressionInvocation (G10-DART-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/361
- feat(flow): Dart string variants for FunctionReference to MapLiteralEntry (G10-DART-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/363
- feat(truth): list the Dart constructors without a body by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/365
- feat(flow): Dart string variants for the former ask rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/366
- feat(flow): Dart string variant for PatternField by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/367
- feat(flow): Rust string variants for if, break and continue (G10-RUST-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/369
- feat(flow): Rust string variants for loops and label blocks (G10-RUST-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/370
- feat(flow): Rust string variants for match expressions (G10-RUST-2) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/371
- feat(flow): Rust string variants for let statements and the first patterns by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/381
- feat(flow): Rust string variants for patterns, enums, extern blocks and functions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/382
- feat(flow): Rust string variants for typed self, generics and inherent impls by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/383
- feat(flow): Rust string variants for outer attributes and cfg by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/385
- feat(flow): Rust string variants for method calls, operators, borrow and comparisons by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/376
- feat(flow): Rust string variants for compound assignment, deref, try, path and range expressions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/380
- feat(flow): Rust string variants for trait impls, statics, structs, traits (G10-RUST-5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/377
- feat(flow): Rust string variants for return, struct, tuple and statement expressions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/384
- feat(flow): Rust string variants for bounds and pointer, slice, fn and object types (G10-RUST-5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/378
- feat(flow): Rust string variants for trait object, tuple types, qualified paths (G10-RUST-5) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/379
- feat(flow): Rust string variants for macros, int-only inline asm rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/386
- feat(flow): Rust string variants for thread-scope, thread-spawn, vec, write rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/391
- feat(flow): Rust string variants for assert, dbg, format, mpsc, mutex, panic, println traps by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/392
- feat(table): check-grammar --no-todo fails a flow row with neither a string flow nor string_reason by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/394
### Bug Fixes
- fix(flow): Dart locals hid the probe; check-grammar rejects it by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/327
- fix(flow): Go EmptyStmt and GenDecl#var-group reasons by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/331
- fix(harness): input index schema, arch-only note, Rust braces, hand-edit check by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/330
- fix(flow): Rust raw-mut/deref-mut read variants test the read alone by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/334
- fix(harness): skip the sandbox's .claude entry in template dirs by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/354
- fix(coverage): site and COVERAGE.md agree on int-only rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/372
- fix(flow): Go meaning follow-ups from G10 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/374
- fix(flow): restore Go CallExpr builtin-min flow by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/389
- fix(flow): restore Rust int shapes lost to the G10 string bodies by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/388
- fix(flow): Dart G10 follow-ups (catch stack trace, null-aware decls, bodiless list) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/390
- fix(harness): G10 review follow-ups in harness code by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/395
- fix(ci): install the pinned Rust toolchain in the go job; correct the G10 check by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/397
### Other changes
- docs: fix DESIGN.md and CI-TIME.md text left behind by G8/G9 by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/326
- docs: G10 plan, string variant or int-only per flow row, and the task split by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/335
- docs: record G10 ask decisions and assign the 23 former ask rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/337
- feat(flow): Rust string variants for array, index, await and async block expressions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/358
- feat(flow): Rust string variants for block, unsafe block and call expressions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/359
- feat(flow): Rust string variants for closure, field and grouped expressions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/360
- refactor(table): read only <Kind>.json files in kind directories by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/364
- docs: start the G10 check in DESIGN.md §10 with Go and Dart evidence by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/368
- fix(truth): Dart bodiless constructor list: mixin applications, primary constructors, enum wording by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/373
- refactor(truth): one input-hash file per Rust fixture by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/375
- docs: G10 review follow-ups in DESIGN, CI-TIME and G10-PLAN by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/387
- docs: measure the whole CI time after the G10 string variants by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/393
- docs: G10 check in DESIGN.md §10 (G10 condition 6) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/396

## [v0.2.0](https://github.com/yagihash/rivus-bench/compare/v0.1.0...v0.2.0) - 2026-12-06

### Features
- docs(flow): Rust meaning tables for async, Drop, unsafe, asm, macros, threads (combined stack of 00209) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/272
- feat(flow): Go meaning tables or flow reasons for the expression rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/301
- feat(flow): Dart meaning tables for assignment, calls and closures by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/300
- feat(flow): Dart meaning tables for properties, collections and records by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/302
- feat(flow): Go meaning tables for the control-flow statement rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/303
- feat(flow): Go meaning tables or reasons for the other statement rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/304
- feat(flow): Dart flow for conditional, type tests, switch guard, throw, dot shorthands by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/306
- feat(flow): Dart flow reasons for literals, strings and identifiers by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/307
- feat(flow): Go meaning tables or flow reasons for the declaration rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/305
- feat(flow): Go meaning tables or flow reasons for the type rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/308
- feat(flow): Dart meaning tables for loops, jumps and return by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/311
- feat(flow): Dart meaning tables for switch, try and assert by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/312
- feat(flow): Dart meaning tables or flow reasons for the pattern rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/310
- feat(flow): Dart meaning tables or flow reasons for declaration and type rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/309
- feat(flow): Dart flow truth for blocks, declarations and empty statements by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/313
- feat(table): check-grammar --no-todo, on in CI for Go, Dart and Rust by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/314
- feat(table): flow_same_as on same-path rows, checked by check-grammar by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/317
- feat(flow): Go and Dart same-path rows name their covering rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/320
- feat: name the covering rows of Rust same-path rows by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/321
- feat(table): same-path without flow_same_as fails check-grammar by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/323
- feat(table): fail no-value/same-path rows without a reason text by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/325
### Bug Fixes
- refactor(harness): small harness fixes from the Rust CI and truth reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/298
### Other changes
- docs(flow): Rust meaning tables for the last todo rows (drops, cfg, const block) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/294
- chore(release): list unlabeled PRs in release notes by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/296
- refactor(truth): one shared hash in _inputs.json and a one-per-line via list by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/295
- docs(flow): Rust meaning table follow-ups from the stage 8 reviews by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/297
- docs: check the stage 8 end conditions and re-measure the Rust CI time by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/299
- docs: measure the whole CI after the Go and Dart flow variants (G9) by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/316
- docs: bring DESIGN.md and truth formats in line with the implementation by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/315
- docs: check the G9 end conditions and the first goal's end conditions by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/318
- docs(flow): reason texts for Go and Dart rows without flow truth by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/322
- docs(flow): reason texts for the Rust LiteralExpression rows whose flow_reason has none by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/324

## [v0.1.0](https://github.com/yagihash/rivus-bench/commits/v0.1.0) - 2026-12-06

### Features
- docs(flow): Rust meaning tables for functions and parameters by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/261
- docs(flow): Rust meaning tables for structs, enums, unions and types by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/264
- docs(flow): Rust meaning tables for traits, impls and dyn Trait by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/268
- docs(flow): Rust meaning tables for generics, impl Trait and paths by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/271
- docs(flow): Rust meaning tables for closures and std callbacks by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/273
- feat(truth): take-truth -timings: build/run time per fixture by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/277
- refactor(dart): fixtures import the runtime through package: by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/276
- feat(truth): take-truth -only takes the fixtures that match a glob by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/280
- feat(truth): input hash index and take-truth -skip-unchanged by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/281
- feat(truth): take-truth -verify-inputs; DESIGN.md §6 on the input hash by @yagihash-cage-developer[bot] in https://github.com/yagihash/rivus-bench/pull/282
### Dependencies
- chore: check-actions-security を v0.3.0 に更新する by @yagihash in https://github.com/yagihash/rivus-bench/pull/22
