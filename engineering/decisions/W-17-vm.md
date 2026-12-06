# W-17：VM 通用執行路徑

需求：REQ-001、REQ-005、REQ-011、REQ-015、REQ-016、REQ-025、REQ-026。局部測試對應 T-009、T-010、T-029～T-032、T-051、T-052。實作進度以 [W-17](../implementation/W-17.md) 為準，本文件記錄設計決定與理由。

本文件供 VM、編譯器與 Runtime 維護者使用。W-17 是第一個能把 PHP 原始碼端對端執行的工作包，建立在 [W-16 的 bytecode 格式](W-16-bytecode.md)、[W-12 陣列](W-12-arrays.md)、W-14 執行框架與 [Runtime 內部配置](runtime-layout.md)之上。

## 開工時的現況（2026-11-11，main 為 d676ee4）

| 部分 | 現況 | W-17 要補的 |
|---|---|---|
| `Engine.Run` | 只回 `UnsupportedError` | 接上編譯器與 VM |
| `Engine.Compile` | 只做語法解析，`Program` 只存語法樹 | 產生經驗證的 bytecode |
| HIR（`internal/ir`） | 結構化的樹，沒有控制流程圖 | 由編譯器走訪產生指令 |
| bytecode 1.0 | 25 個指令、11 個二元運算，沒有一元運算、`!=`、`<=`、陣列寫入、foreach、物件、常數查詢 | 逐批擴充指令 |
| Runtime | execution、heap、value 都是套件私有，以 Go 函式組成動作來測試 | 逐指令的步數與取消檢查、帶檔名行號的錯誤文字、使用者函式 |
| 例外 | 只有 Go 的 `*Throwable{Class, Message}`，沒有 PHP 例外物件 | 第一階段只處理未捕捉的錯誤 |
| 內建函式 | 一個都沒有 | 不在 W-17 範圍，屬於模組工作包 |
| 測試入口 | PHPT 執行器只能跑映像裡的 PHP，沒有 Phego 的 CLI | 讓 Phego 產生可比對的觀測結果 |

## 套件分工

- `internal/vm`：HIR 到 bytecode 的編譯器。它不需要 Runtime，只依賴 `internal/ir` 與 `internal/bytecode`。
- `internal/runtime`：直譯迴圈放在這個套件內。Runtime 的值、heap 與執行框架都是私有型別，另開套件就得匯出整片介面，每個運算還多一層呼叫。規格第 25 章的目錄只是建議，允許調整。
- 根套件：`Engine.Compile` 產生程式，`Engine.Run` 建立請求、執行並把結果轉成 `Result`。

## 分階段交付

W-17 的局部退出條件是「核心程式可執行，錯誤與邊界皆有測試，未支援功能明確回報」。bytecode 目前能表達的 PHP 太少，連 `$i++` 與 `!=` 都沒有，所以第一階段同時把格式擴充到 1.1。

| 階段 | 能執行的 PHP | 編譯時回報不支援的 |
|---|---|---|
| 一 | 純量與字串、所有算術、比較、位元與邏輯運算、型別轉換、`++`／`--`、區域變數、陣列的建立、讀取、單層寫入、`isset`、`unset`、if、迴圈、switch、`exit`、固定位置參數的使用者函式、頂層 `return` | foreach、參照、物件與類別、try／catch、closure、常數、include、eval、內建函式、參數預設值與型別 |
| 二 | 陣列元素的複合指定、`??=`、`++`／`--`，任意層的巢狀寫入與 `unset`，`foreach` 傳值，參數預設值，讀寫字串位移 | foreach 傳參照、解構、走訪物件，透過非變數寫入陣列，參照，參數型別、傳參照與不定參數，具名引數，以常數為預設值，PHP 不 intern 的字串預設值 |
| 三 | 參照指定 `$a = &$b`（變數與任意層元素都可以當來源或目標），`foreach` 傳參照，傳參照的參數（含預設值） | 解構、走訪物件，參照到函式呼叫結果或屬性，把不是變數的值傳給傳參照參數，兩個元素之間參照指定的運算式值，`global`、`static`，陣列字面值裡的 `&$x`，回傳參照，參數型別與不定參數，具名引數 |
| 四 | 解構：`[$a, $b] = $x`、`list()`、跳過的位置、任意運算式的 key、巢狀樣式、元素目標（含 `$a[]`）、解構運算式的值、`foreach` 搭配樣式（含 key）、傳參照的元素 `[&$a]`（含巢狀與 foreach）、右邊不是陣列、缺少的 key、左右互相影響的寫法 | 物件與靜態屬性目標，`[...$rest]`（PHP 的編譯錯誤），`[&$a] = f()`，從元素解構參照的運算式值，走訪物件，其他第三階段右欄的項目 |
| 五 | 頂層與 namespace 裡的 `const`（含相依的值、陣列值、重複宣告的警告、未定義常數的錯誤、namespace 裡退回全域的查詢）、`php -n` 的 1,792 個預先定義常數（三個 profile 各自的值、已棄用常數的通知）、以常數為參數預設值、magic constant、`match`（多條件、`default`、`match(true)`、沒有命中的 `UnhandledMatchError`）、`empty()`（變數、任意層元素、字串位移、運算式）、`@`（巢狀、函式呼叫內的警告、display 與 log 兩條路、不同的 `error_reporting`） | `define()`、`constant()`、`defined()`（內建函式），STDIN／STDOUT／STDERR（資源），CHAR_MAX 與 PHP_BUILD_DATE（依 CPU 架構而異），類別常數，trait 裡的 `__CLASS__`，`global`、`static`，不定參數，具名引數，物件，try／catch |
| 六 | `global`（函式內與頂層、不存在時建立 null、`unset` 只解除函式裡的綁定、宿主以 `WithGlobal` 提供的值）、`static` 變數（字面值與任意運算式的初始值、第一次執行到才求值、多個宣告、遞迴）、不定參數（`...$rest`、`&...$refs`、接在有預設值的參數後面）、引數展開（`f(...$a)`、多段展開、字串 key 成為具名引數、對傳參照參數建立參照）、具名引數（任意順序、略過有預設值的參數、多出的名稱收進不定參數、傳參照） | `$GLOBALS`、`global $$name`，`func_get_args()` 等內建函式，展開物件與 Traversable，把不是變數的值以名稱傳給傳參照參數，參數型別，類別與方法，closure，try／catch |
| 七 A | 類別、介面、trait 的宣告（含提早綁定與條件式宣告、繼承規則的 fatal）、`new`、屬性與 static 屬性的讀寫（typed、readonly、動態屬性、陣列寫入、複合指定、`++`／`--`、`??=`、`unset`、`isset`、`empty`、參照）、方法與 static 方法、`$this`、`self`／`parent`／`static`、`::class`、類別常數、參數與回傳型別、magic method、`instanceof`、`clone`、物件比較與轉型、走訪物件、nullsafe、`$callable()` | closure 與箭頭函式、first-class callable（七 B），try／catch／finally、`throw`、例外類別（七 C），enum、property hooks、非對稱可見度、屬性與類別上的 attribute、匿名類別、回傳參照、generator、stdClass 與 Stringable 以外的內建類別、把元素或屬性傳給執行期才知道的被呼叫者的傳參照參數 |
| 七 B | closure 物件（呼叫、具名與展開引數、傳參照參數、型別、`instanceof Closure`、比較、`clone`、轉型）、`use` 傳值與傳參照捕捉、closure 裡的 `static` 變數、方法裡自動綁定的 `$this` 與類別範圍、static closure、箭頭函式與自動捕捉、first-class callable（`f(...)`、`$o->m(...)`、`A::m(...)`、`static::m(...)`、`$closure(...)`、`'f'(...)`、陣列 `[$o, 'm']` 接 `(...)`）、以字串 `A::m` 與陣列呼叫方法、`Closure::bind`／`bindTo`／`call`／`fromCallable`、把元素或屬性傳給執行期才知道的被呼叫者的傳參照參數 | try／catch／finally、`throw`、例外類別（七 C），generator，回傳參照的函式與 closure（`fn &` 除外），內建函式的 `strlen(...)`、需要 callable 的內建函式、Reflection，其他七 A 右欄的項目 |
| 七 C | `try`／`catch`／`finally`（多個 catch、`catch (A \| B $e)`、不寫變數的 catch、依繼承比對、不存在的類別、巢狀、跨函式與 closure 的傳播、`return`／`break`／`continue` 經過 finally、finally 的 `return` 取代回傳值或例外、finally 再丟出時的 previous）、`throw` 陳述式與運算式、Core 與 SPL 的 26 個例外類別與它們的屬性和方法、繼承它們的類別、所有引擎錯誤都能捕捉、未捕捉回報的 `Next` 串接 | generator，回傳參照的函式，`set_exception_handler`、`set_error_handler` 等內建函式，Reflection，其他擴充的例外類別（`JsonException` 等）與 `FiberError`，enum、匿名類別、`goto`，其他七 A 右欄的項目 |
| 八 | 展開時照 PHP 的順序釋放（還沒完成的呼叫由內而外，再依 live range 的起點釋放暫存值）、`return` 經過迴圈與 finally 的順序、`switch` 主體的暫存值、巢狀執行裡的 `exit`；generator（函式、方法、closure、箭頭函式、傳參照的 generator）、`Generator` 的方法與錯誤、`yield` 的各種形式、`yield from` 陣列與 Traversable 與 generator、generator 的 finally 與丟棄、`Traversable`、`Iterator`、`IteratorAggregate`（含 tentative return type 與 `#[\ReturnTypeWillChange]`）、`foreach` 與 `f(...$x)` 走訪物件 | Fiber，一般函式與方法的回傳參照，`iterator_to_array` 等內建函式，`ArrayIterator` 等 SPL 類別，Reflection，方法以外的屬性（attribute），其他七 A 右欄的項目 |
| 之後 | 依上表右欄逐批加入，每批都擴充格式、編譯器、VM 與對照測試 | |

不支援的語法在編譯時回報帶位置的 `UnsupportedError`，不產生會靜默略過的指令。完整產品的範圍不變，階段只決定交付順序。

## bytecode 1.1 新增的指令

格式版本的 minor 由 0 改為 1，1.0 的檔案照樣能載入。操作數規則在 [W-16 文件的指令表](W-16-bytecode.md)。

| 指令 | 用途 |
|---|---|
| Unary | `!`、負號、正號、`~` |
| Cast | 轉成 bool、int、float、string、array |
| IncDec | 對一個位置做前置或後置的遞增、遞減 |
| ArraySet、ArrayAppend、ArrayUnset | `$a[k] = v`、`$a[] = v`、`unset($a[k])`。ArraySet 與 ArrayAppend 的 Aux 可標示鍵或值是變數位置，由指令在容器檢查之後自己讀取 |
| ArrayAdd | 對陣列字面值加一個元素，鍵的規則照 PHP 的字面值：未定義變數當鍵只發未定義警告 |
| Isset、ArrayIsset | `isset($x)`、`isset($a[k])` |
| Unset | `unset($x)` |
| Exit | `exit`，可帶狀態 |
| Binary 新增 | `%`、`**`、`<<`、`>>`、`!=`、`!==`、`<=`、`<=>`、`xor` |
| Load、ArrayGet 的 Aux | 1 表示安靜讀取，給 `isset`、`??` 使用，不發未定義警告 |

`>` 與 `>=` 沒有自己的運算：PHP 自己也是把兩個運算元交換後用 `<` 與 `<=`，運算元的求值順序由編譯器照原順序放進暫存器來維持。

## 顯示錯誤與記錄錯誤

- 錯誤文字由 VM 產生，包含檔名、行號與 fatal 的 stack trace，必須和 PHP 一字不差。
- 開啟 display_errors 時，文字經輸出層的 `write()` 送出，所以會進入輸出緩衝。`Result.Diagnostics` 是 log_errors 的管道。
- 公開 API 新增 `phego.WithINI(name, value)` 這個 `RunOption`，設定當次執行的 INI 值。這是只增加、不更動既有介面的 Go 嵌入契約變更，專案負責人於 2026-11-11 核准。階段一接受 display_errors、log_errors、html_errors 與 error_reporting，其他名稱回報 `ConfigError`，不靜默忽略。預設值和 `php -n` 相同。

## 安全與並行

- 每個語意步驟先檢查取消與步數，再執行副作用。迴圈回邊、函式進出都有檢查點。
- 驗證器通過不代表每條指令都檢查過：不可達的指令只做操作數形狀檢查，不做資料流檢查。VM 對暫存器、常數、函式與跳躍目標的索引不依賴這點。
- 編譯後的程式可由多個 goroutine 同時執行。暫存器、區域變數、引數堆疊與待處理的完成狀態都屬於當次執行，不放進程式物件。

## 分派、frame、區域變數與取消檢查的布局

每一項都把候選做法放進同一個測試執行檔，跑同樣的五個工作量，先確認輸出、回傳值與步數完全相同，再比時間。工作量是算術迴圈、分支加 `%` 與比較、以 `.` 串接字串、遞迴的 `fib(18)`、陣列填入與讀取。量測在 GitHub 的 ubuntu-24.04（amd64）與 ubuntu-24.04-arm runner 上各交替執行 10 輪，以 benchstat 比較（`tools/benchstat-variants.sh`，「VM layout benchmarks」工作流程，commit 5545d4f）。原始輸出在 [W-17 證據目錄](../implementation/evidence/W-17-vm/benchstat)。

| 項目 | 採用 | 其他候選在 CI 上的結果 | 理由 |
|---|---|---|---|
| 分派 | 單一 `switch` 迴圈 | 預先解碼成 closure：五個工作量都慢，amd64 慢 11～78%，arm64 慢 11～63%。比較加分支的合併指令：十格中七格量不出差異，其餘三格在 −1.5% 到 +1.3% 之間 | closure 每條指令多一次間接呼叫，還要為每個程式配置 closure。合併指令沒有可量到的好處，不值得多一條執行路徑 |
| frame | 每次執行一塊連續的值陣列，各 frame 取其中一段 | 每次呼叫新配置：`fib` 慢 60%（amd64）與 94%（arm64），其餘量不出差異。每個深度各自重用：`fib` 慢 0.7～1.0%，其餘量不出差異 | 連續陣列配置次數最少，時間不輸其他做法 |
| 區域變數 | frame 自己擁有的位置 | 沿用 `local()` 逐一登記：慢 220%（amd64）與 245%（arm64），配置次數由 23 次變成 8,422 次 | `local()` 每次登記都掃描所有 frame，[Runtime 內部配置](runtime-layout.md)的後續事項已指出這是每次呼叫的主要成本。VM 不再呼叫它，其他呼叫者不受影響 |
| 取消檢查 | 回邊、呼叫、回傳、Checkpoint，以及每 1,024 條直線指令 | 每條指令都檢查：amd64 慢 9～69%，arm64 慢 8～46% | 步數仍然每條指令計量，取消最多延後 1,024 條指令被看見 |

W-16 以合成工作量選了 `switch` 當起點，並要求用真實的值與 Runtime 呼叫重測。這次的結果和當時不同：closure 在 W-16 的 branch-heavy 合成測試比 `switch` 快，在真實的值上則全面較慢。

## 階段二

格式升到 1.2，新增 FetchDim、IterInit、IterNext、IterKey 與 ParamDefault。1.0 與 1.1 的檔案照樣能載入，其中出現 1.2 指令時以 `ErrInvalid` 拒絕。操作數規則在 [W-16 文件](W-16-bytecode.md)。

- **元素寫入**照 PHP 的取值順序：先檢查容器，再讀鍵、轉換鍵、讀值、寫入。元素位置只能用在編譯器產生的那一段直線指令裡，驗證器會拒絕其他用法，所以手寫的 bytecode 也無法經由過期的位置寫入。
- **`foreach` 傳值**走訪迴圈開始時的陣列，靠寫入時複製保留，不提前複製。走訪狀態放在暫存器，屬於當次執行，每一圈都檢查取消。
- **參數預設值**照 PHP 的快取：同一次執行中，不是共享計數型別的預設值只在第一次省略引數時求值，裡面的警告只印一次。快取屬於當次執行，不放進共用的程式物件。字串是否被 intern 依各字面值與運算子的結果型別判斷，PHP 不 intern 的寫法一律在 `Compile` 拒絕，不在執行期猜測。這條規則是在固定映像量 50 種寫法歸納出來的。
- **字串位移**的補空白與複製分塊進行並檢查取消。延長字串的寫入接在緩衝區後面，20 萬次寫入由 1.1 秒、20.7 GB 降到 31～41 毫秒、0.5 MB。

測試程式加到 192 個，三個 profile 各 576 項全部和 PHP 8.5.12 逐位元組相同。階段一回報不支援的三個程式也通過了。兩位獨立審查者分別跑了 611 個 PHP 行為探測與惡意 bytecode、取消、隔離、格式相容的檢查，沒有 P0 或 P1。另以 3,000 個隨機程式對照 PHP，0 個不同。

## 階段三

格式升到 1.3，新增 Bind 與 MakeRef，IterInit 與 IterNext 加上 IterByRef，FetchDim 加上 FetchForRef 用途。1.0 到 1.2 的檔案照樣能載入，其中出現 1.3 的指令時以 `ErrInvalid` 拒絕。操作數規則在 [W-16 文件](W-16-bytecode.md)。

- **參照指定**照 zend_compile_assign_ref 的順序：先算目標的 key，再取來源，最後才取目標的元素。兩邊都不只是變數時，取完來源就先把它變成參照（MakeRef），再去取目標，這樣目標的寫入讓陣列搬家時，手上也不會留著指向舊位置的指標（PHP bug #71539 的修法）。元素是用來當參照的那一層，字串位移的錯誤是 `Cannot create references to/from string offsets`。來源是未定義的變數或元素時，參照裡放的是 null，不發警告。
- **傳參照的參數**在呼叫端照 SEND_REF，每個引數在它自己的位置變成參照，所以後面的引數改到同一個變數時，函式看到的是改過的值。被呼叫端以 Bind 接收；省略引數時預設值照樣進入每次執行的預設值快取。
- **foreach 傳參照**照 FE_RESET_RW：主體是陣列時迴圈自己握有一份參照，主體是未定義變數時發出警告、不建立變數，不是陣列時不變成參照。每一圈照 FE_FETCH_RW 跟著變數目前的陣列走，迴圈中途換掉陣列、刪除或加入元素，都和 heap.foreachRef（W-12 依 PHP 8.5.12 實作的走訪）結果相同，走訪位置記在陣列上，迴圈結束或函式返回時清掉。值的目標是元素時，先取出元素的參照，再取目標元素綁上去。
- **暫存器裡的參照**只有 MakeRef 和傳參照的 IterNext 會產生，下一個 Push 或 Bind 就用掉，驗證器也不讓 Bind 之後再讀同一個暫存器，參照計數不會因為暫存器多留一份而改變陣列複製時的行為。

獨立審查跑了約 90 個 PHP 探測程式，沒有 P0 或 P1，找到的四個問題都已修正並加上修正前會失敗的回歸測試：

- `foreach ($a[] as &$v)` 原本在 `Compile` 回報 PHP 的 `Cannot use [] for reading`。PHP 對傳參照 foreach 的變數主體以寫入編譯（zend_compile_foreach 的 BP_VAR_W），所以會新增 `$a[0] = null` 再警告主體不是陣列；傳值的 foreach 仍是那個 fatal。
- 傳參照引數的參照原本在 Push 後仍留在暫存器。一般函式靠 liveness 釋放，大到跳過 liveness 的函式（暫存器乘指令數超過 vmLivenessWords）會多一個持有者，陣列複製時共用了 PHP 會複製的元素。現在 Push 把暫存器裡的參照移交給引數堆疊。
- 迭代器暫存器原本只靠槽位編號找到走訪狀態，手寫 bytecode 留下的複本會在槽位重用後走訪別的迴圈；以 Const 等指令覆寫迭代器暫存器時，走訪狀態也不會釋放。現在狀態比對迴圈的參照與每次重用遞增的世代，所有覆寫暫存器的路徑都經過會結束走訪的釋放。
- CallValue 原本是唯一不解開暫存器裡參照的指令。

複查確認四項都已修正，另外找到一個 P3：同一個走訪槽位重用 2^31 次之後，世代編號讓識別碼變成負數，正常的迴圈也會被拒絕。現在以無號比較，世代將要繞回的槽位直接停用，不再重用。

測試程式加到 220 個，三個 profile 各 660 項全部和 PHP 8.5.12 逐位元組相同。

## 階段四

格式升到 1.4，沒有新增指令：ArrayGet 多一個 Aux 2（ZEND_FETCH_LIST_R），FetchDim 多一個 FetchContainerValue 旗標（ZEND_FETCH_LIST_W 對 VAR 容器的寫入取元素）。1.0 到 1.3 的檔案照樣能載入，其中出現 1.4 的內容時以 `ErrInvalid` 拒絕並指出需要 1.4。操作數規則在 [W-16 文件](W-16-bytecode.md)。因為只是現有指令的新 Aux，沒有做布局量測。

- **順序**照 zend_compile_assign 的 ZEND_AST_ARRAY 分支與 zend_compile_list_assign。右邊是變數時先複製（QM_ASSIGN），所以 `[$a, $b] = $a` 與 `[$a[0], $a[1]] = $a` 讀的是原本的陣列；其他右邊只求值一次。每個元素依序：有 key 就先算 key（key 是變數時由讀取指令自己讀），用 FETCH_LIST_R 取出元素，再指定給目標；元素目標的 key 在取出元素之後才算；巢狀樣式從取出的元素再解構。PHP 8.5.12 的原始碼裡沒有 `zend_list_has_assign_to_self`，變數右邊一律複製，Phego 照做。
- **右邊不是陣列**：null 安靜讀到 null；int、float、bool、string 發出 `Cannot use T as array`（T 是型別名稱，true 與 false 都是 bool）並讀到 null；字串不當成字串位移。缺少的 key 發出 `Undefined array key`。
- **傳參照的元素**：右邊先變成參照（MakeRef）放進暫存器，整個指定期間持有；要綁參照的元素（以及含參照的巢狀樣式）用 FetchDim（FetchWrite、FetchForRef、FetchContainerValue）從這個參照取元素，再 MakeRef、Bind；其他元素透過參照用 FETCH_LIST_R 讀。指定結束時以 Drop 釋放暫存器裡的參照，不等 liveness：PHP 在陳述式結束時釋放 VAR，之後複製陣列時參照計數為 1 的元素會被拆開，`internal/runtime/vm_list_test.go` 用跳過 liveness 的函式證明少了 Drop 時複製會共用元素。巢狀含參照的子樣式的 VAR 也一樣在子樣式結束時 Drop。`foreach` 的樣式裡有參照時整個迴圈變成傳參照（zend_propagate_list_refs），IterNext 把元素的參照放進暫存器，樣式綁完後 Drop。
- **行號**照 zend_compile_list_assign 留下的 `CG(zend_lineno)`：第一個元素的 FETCH 在右邊結束的行；變數目標指定後，行移到那個變數的行；元素目標與參照目標留在 FETCH 的行；右邊是變數時，複製發生在樣式第一個元素的行。為了讓多行的寫法逐位元組相同，另外修正兩個前端與 HIR 的行號：空的陣列字面值取右括號那一行（zend_ast_create_list 沒有子節點時取當時的行），兩個字面值的 `.` 由 PHP 的 parser 折疊成一個字串（zend_ast_create_concat_op），行號是右運算元後面那個 token 的行，HIR 以 `FoldLine` 記下，VM 在 Concat 之後把行停在那裡。
- **編譯期拒絕**：`[...$rest]`、空樣式、混用 key、混用 `[]` 與 `list()`、`array()` 當目標、對不能參照的值取參照、`foreach` 的 key 是樣式，都照 PHP 的編譯錯誤訊息，由 lowering 回報。物件與靜態屬性目標回報帶位置的 `UnsupportedError`。

獨立審查跑了 118 個 PHP 探測程式，另以 1,300 層巢狀的超大函式確認關閉 liveness 時暫存器沒有殘留可見的參照。沒有 P0 或 P1；找到的問題都已修正並加上修正前會失敗的回歸 fixture（修正前的輸出在 [stage4/red-review-fixes.txt](../implementation/evidence/W-17-vm/stage4/red-review-fixes.txt)）：

- **透過參照碰到 false 容器時多印 Deprecated**（P2）。zend_fetch_dimension_address 的 IS_REFERENCE 分支對 null 與 false 直接 array_init，unset 模式直接回 null，都不呼叫 zend_false_to_array_deprecated；只有 ASSIGN_DIM 與 ASSIGN_DIM_OP 會先解參照再警告。傳參照解構的容器一定是參照，所以 `[&$a] = $f`（`$f = false`）每次都多一行；`$r = &$h; $h[0][1] = 1`、`$x = &$m[0]`、`unset($m[0][1])` 從第二階段起就有同樣的問題。現在 FetchDim 的容器是參照時不發這個通知，ASSIGN_DIM_OP 的最後一層除外。
- **樣式裡的編譯錯誤行號**（P3）。lowering 在每個元素之後把目前行停在目標的行，PHP 則是元素目標與參照目標都留在取值那一行、變數目標移到變數那一行；foreach 的樣式從主體結束的行開始。七個 `fatal_list_lines_*` fixture 的 `Cannot mix`、`Spread operator` 與 `Cannot use empty array entries` 行號現在和 PHP 相同。
- **從元素解構參照的運算式值與 `[&$a] = f()`**（P3）在 `Compile` 回報帶位置的不支援，不會跑出錯的輸出；列在已知缺口。審查者建議的做法是 Drop 之前先從參照讀值，但目前沒有把 Value 暫存器裡的參照解開複製的指令，留給之後的階段。

測試程式加到 263 個（新增 24 個 `list_*`、`foreach_list_*`、`ref_*` 與 18 個 `fatal_list_*`），三個 profile 各 789 項全部和 PHP 8.5.12 逐位元組相同。

## 階段五

格式升到 1.5，新增 FetchConst、DeclareConst、BeginSilence、EndSilence 與 MatchError 五個指令，以及 ArrayIsset 的 Aux 1（`empty($a[k])`）。1.0 到 1.4 的檔案照樣能載入，其中出現 1.5 的內容時以 `ErrInvalid` 拒絕並指出需要 1.5。操作數規則在 [W-16 文件](W-16-bytecode.md)。這五個指令都沒有現有指令能組合出來：沒有指令能讀寫 error_reporting、查詢或登錄常數，也沒有指令能拋出帶格式訊息的錯誤；`match` 的比較與分支、`empty()` 的變數與運算式形式則用 Identical、Branch、安靜的 Load 與 Not 組合。分派用的 `switch` 多了五個 case，以 main 與本分支各自建置的測試執行檔交替各跑 6 輪 `BenchmarkVMDispatch/*/switch`，五個工作量的中位數差在 −3.4% 到 +5.4% 之間，每格的 6 輪範圍互相重疊，原始輸出在 [stage5/bench-main.txt](../implementation/evidence/W-17-vm/stage5/bench-main.txt) 與 [stage5/bench-stage5.txt](../implementation/evidence/W-17-vm/stage5/bench-stage5.txt)。

- **預先定義的常數**在 `internal/phpconst`，由 `gen/constants.php` 在固定映像裡用 `get_defined_constants()` 產生，64 位元的表來自 arm64 映像、32 位元的表來自 386 映像，每個名稱記下值、型別，以及 `ReflectionConstant::isDeprecated()` 為真時實際觸發的 Deprecated 訊息（E_STRICT 等 56 個）。amd64 映像的表和 arm64 的只有 CHAR_MAX（127 對 255）與 PHP_BUILD_DATE 不同，兩者記為「依平台而異」：profile 目前沒有 CPU 架構欄位，程式讀到它們時 `Compile` 回報帶位置的不支援，不猜值。STDIN、STDOUT、STDERR 是資源，同樣只記名稱並拒絕。表唯讀且可共用。
- **編譯期折疊**照 zend_try_ct_eval_const：不需要執行期退回全域名稱、而且不是已棄用的預先定義常數，在編譯時換成它的值；其他名稱（使用者常數、namespace 裡未限定的名稱、已棄用的常數）用 FetchConst 在執行時查。查詢的鍵是 namespace 部分小寫、常數名稱照寫法，和 zend_register_constant 一致，所以 `\A\c` 找得到 `namespace a\B; const c`，而 `\B\C` 找不到。未定義常數的錯誤文字用原始寫法（含 namespace 前綴）。
- **使用者常數**屬於當次執行：DeclareConst 把值登錄進 vmState 的表，執行結束時釋放，Program 不會留下任何一次執行的常數，同一個 Program 的多次執行與並行執行互不相見（`internal/runtime/vm_stage5_test.go`）。重複宣告、宣告預先定義的名稱、`__COMPILER_HALT_OFFSET__` 與大小寫不分的 true／false／null 都只發出 PHP 的 `Constant %s already defined` 警告。
- **宣告的行號**照 zend_compile_const_decl：值在 DECLARE_CONST 執行時才求值（zval_update_constant_ex），所有診斷都帶那條指令的行號，而那個行號是 CG(zend_lineno) 當時的值：陳述式的行（第一個常數名稱的行），被值裡每個編譯時折疊不了的常數引用依序移到它的行（zend_compile_const_expr_const），而且同一個陳述式裡不會移回來。所以 `const A = 1,\n B =\n UNDEF\n + 1;` 的錯誤在 UNDEF 那一行，`const A = 1,\n B = C,\n D = 2 + [];` 的 TypeError 在 C 那一行。值的程式碼以 `pinned` 固定在這個行號編譯。
- **match** 照 zend_compile_match 的兩種形式。至少兩個條件而且全部是編譯時已知的整數或字串時，PHP 用 jump table（ZEND_MATCH），變數主體只讀一次、在主體的行發出未定義警告；否則每個條件依序編譯，再以 CASE_STRICT／IS_IDENTICAL 比較，變數主體在每次比較時重讀，警告在條件的行。兩種形式都用 Identical 與 Branch 表達，差別只在主體變數何時 Load。沒有 `default` 時走到 MatchError，它讀未定義的主體變數不發警告，行號在 jump table 形式是主體的行、否則是最後一個條件的行。訊息照 smart_str_append_scalar：字串加引號、截到 15 個 byte 加 `...`，浮點帶 `.0`，陣列是 `of type array`。
- **match 條件的折疊**照 PHP 編譯器的順序：can_match_use_jumptable 依序對每個條件做 zend_eval_const_expr，遇到第一個不是整數或字串的條件就停止。折疊出新 zval 的條件（true／false／null、magic constant、預先定義常數、常數上的運算、cast、常數陣列或字串的元素、陣列字面值）會拿到當時 CG(zend_lineno) 的值，也就是主體的行；掃描器產生的純量（HIR 的 `FlagScanned`）與 parser 折疊的字串串接保留自己的行；條件為常數的 `?:` 與 `??` 換成選到的那個運算元，保留它自己的行；整個條件折不了時，裡面能折的運算元照樣換成主體行上的 zval（`$a + PHP_INT_SIZE` 的比較因此落在主體的行）；停止之後的條件保留自己的行。這由 lowering 在 `internal/ir` 的 `match()` 做同樣的折疊（`evalMatchCondition`），編譯器只看到折疊後的字面值，jump table 的判斷也以它們為準。為了讓 `PHP_INT_SIZE * 2` 這類運算式能折疊，IR 的常數求值把不需要退回全域、也沒有被棄用的預先定義常數當成編譯期的值，和 zend_try_ct_eval_const 一致；cast 照 zend_try_ct_eval_cast（字串以數字開頭的部分轉換、NAN 與浮點轉字串不折）。
- **empty()** 照 zend_compile_isset_or_empty：變數是安靜的 Load 接 Not（ISSET_ISEMPTY_CV），元素是每一層安靜的 ArrayGet 接 ArrayIsset Aux 1（ISSET_ISEMPTY_DIM_OBJ 的 ZEND_ISEMPTY），其他運算式是 `!expr`。字串容器照 zend_isempty_dim_slow 以位置判斷：位置在範圍內時只有 `"0"` 算空；`"1x"` 這類開頭是數字的字串位移在 `empty()` 不發警告，在讀取時發 `Illegal string offset`，所以元素形式不能用安靜讀取加 Not 組合。
- **@** 照 zend_compile_silence：BeginSilence 把 error_reporting 存進暫存器並只留下 E_FATAL_ERRORS 的位元，運算式在中間編譯（變數也在裡面才 Load，對應 PHP 強制的 FETCH），EndSilence 在目前值只剩 fatal 位元時還原存下的值；巢狀的內層存到的已是只剩 fatal 的值，所以由外層還原。error_reporting 是 vmState 的欄位，`errorChannels.excluded` 跟著它，每次執行從 INI 值開始，一個請求的 `@` 不影響另一個請求。fatal（未捕捉的錯誤）照樣顯示，因為 E_ERROR 留在遮罩裡；`exit` 與未捕捉錯誤結束執行時不需要還原，PHP 在同樣情況下也沒有可觀察的差別。
- **FetchConst 的執行期快取**照 ZEND_FETCH_CONSTANT 的 cache slot：每條指令在一次執行裡第一次解析到的常數（已棄用的除外）會記住，之後都用同一個值。所以 namespace 裡退回全域的名稱，在之後宣告了同名的 namespace 常數後，同一條指令仍讀到全域的值，和 PHP 相同；重複讀取也省掉查表。參數預設值的程式碼不用這個快取（Aux 的 FetchConstNoCache）：PHP 用 zval_update_constant_ex 求預設值，沒有 cache slot，所以 `$d = PHP_OS . "x"` 每次呼叫都重新查，之後宣告的 namespace 常數會被看到；預設值就是一個常數名稱時（FetchConstDefault），純量結果記成參數的預設值快取，和 RECV_INIT 保留不計數的結果一樣，陣列則每次重新求。快取屬於當次執行，正常結束時釋放；fatal 或宿主停止時和其他執行狀態一樣留給請求拆除。
- **對照測試的 INI 覆寫**：fixture 在開頭標籤後的 `// ini: error_reporting=30717` 這類註解會由 `reference.php` 加成 `-d`，也由 `w17_differential_test.go` 加成 `WithINI`，用來測 error_reporting 不同時 `@` 與一般診斷的結果（只顯示 fatal、全部關閉、關掉 warning 但留 deprecated）。

獨立審查跑了 178 個 PHP 探測程式（amd64 映像全部，386 與 arm64 各 163 與 134 個）、96 個並行執行的隔離與 race 檢查、15 個手寫 bytecode 程式，沒有 P0 或 P1；找到的問題都已修正並加上修正前會失敗的回歸 fixture（修正前的輸出在 [stage5/red-review-fixes.txt](../implementation/evidence/W-17-vm/stage5/red-review-fixes.txt)）：

- **match 條件的折疊不完整**（P2）。原本只有單獨的常數名稱與 IR 已折疊的字面值被當成 jump table 的鍵，`"a" . "b"`、`PHP_INT_SIZE * 2`、`(int) "5"`、`~1`、`true ? 1 : 2` 這類條件走逐條比較，未定義的主體變數就多印警告；沒有 `default` 時 `UnhandledMatchError` 的行號也不同。現在 lowering 照 zend_eval_const_expr 折疊這些條件（`match_jumptable_folded_conditions`、`fatal_match_lines_folded_expression`）。
- **namespace 裡未限定的資源與平台常數在執行期才拒絕**（P2）。`namespace A; echo STDIN;` 原本能通過 `Compile`，執行到那一行才以 Unsupported 結束，輸出已經寫出一部分。單一單元沒有 include、eval 與 `define()`，所以單元沒宣告 `A\STDIN` 時退回全域是確定的，現在 `Compile` 就帶位置拒絕（`internal/vm/compile_test.go`）。
- **退回全域的名稱每次重新解析**（P3）。PHP 把第一次解析的結果記在指令的 cache slot，之後 namespace 裡再宣告同名常數也不會改變那條指令讀到的值；Phego 原本每次重查，所以第二次呼叫讀到新宣告的值。現在每條 FetchConst 在一次執行裡記住第一次的結果（`const_namespace_fallback_cache`）。
- 決策紀錄原本寫「只有 match 條件的行號依賴這個折疊」，但 jump table 的判斷（也就是警告的次數）同樣依賴它；已改寫。

Codex 的審查額度在 PR 開出時已用完，依本階段的規則改由第二位獨立審查者檢查上述修正（efe13b4..ba401b4）：64 個探測程式在 amd64 與 386 映像對照、32 個 goroutine 各 20 次的隔離與 race 檢查，沒有 P0 或 P1。找到並修正：

- **FetchConst 快取套用到參數預設值**（P2，回歸）。`namespace A; function g($d = PHP_OS . "x")` 在 PHP 每次呼叫重新求值，之後宣告的 `A\PHP_OS` 會被看到；快取讓 Phego 一直給舊值。預設值程式碼改為不用指令快取，常數名稱本身當預設值時改記進參數預設值快取（`const_default_fallback_cache`）。
- **短路邏輯折出的字面值行號**（P2，回歸）。lowering 把 `true || $a` 折成字面值時沒有標記，被當成掃描器的純量而保留自己的行。改成反過來標記掃描器產生的字面值（`FlagScanned`），其他字面值一律視為折疊出來的。
- **整個條件折不了時運算元沒有折**、**常數陣列或字串的元素**、**以數字開頭的字串 cast 與 `(array)`**（P2）：`$a + PHP_INT_SIZE`、`[10, 20][1]`、`(int) "12abc"` 現在都照 zend_eval_const_expr 處理（`match_folded_operands_and_elements`）。
- **`#[\Deprecated] const`**（P2）：屬性原本被靜默忽略，現在在 `Compile` 回報不支援。
- **`E_ALL ^ E_WARNING` 當參數預設值**（P3）原本被 intern 判斷拒絕；預先定義常數的非字串值現在算進已知不是字串的運算元（`const_expr_predefined`）。

測試程式加到 329 個（新增 63 個 `const_*`、`magic_*`、`match_*`、`empty_*`、`silence_*`、`return_const_profile` 與對應的 `fatal_*`），三個 profile 各 987 項全部和 PHP 8.5.12 逐位元組相同。

## 階段六

格式升到 1.6，新增 BindGlobal、StaticInit、BindStatic、RecvVariadic、InitCall、SendUnpack 與 CallPending 七個指令、Push 的 Aux PushLoad，以及每個函式的參數表（名稱與是否傳參照、是否有不定參數）。1.0 到 1.5 的檔案照樣能載入，其中出現 1.6 的內容時以 `ErrInvalid` 拒絕並指出需要 1.6。操作數規則在 [W-16 文件](W-16-bytecode.md)。這七個指令都沒有現有指令能組合出來：沒有指令能碰到別的 frame 的變數或跨呼叫保存的值，也沒有指令能讀到超過參數個數的引數，或在執行期才決定引數的個數與位置。位置引數的呼叫仍走原本的 Push 與 Call，不經過新指令。分派用的 `switch` 多了七個 case，Return 多一個「暫存器裡是不是參照」的判斷。以 main（56f8bf5）與本分支各自建置的測試執行檔交替各跑 6 輪 `BenchmarkVMDispatch/*/switch`，五個工作量的中位數差在 −6.2% 到 +5.6% 之間，每格的 6 輪範圍互相重疊，各格最快的一輪相差 +0.3% 到 +1.9%。量測時主機上有其他工作在跑，數字比第五階段雜，原始輸出在 [stage6/bench-main.txt](../implementation/evidence/W-17-vm/stage6/bench-main.txt) 與 [stage6/bench-stage6.txt](../implementation/evidence/W-17-vm/stage6/bench-stage6.txt)。

- **global** 照 ZEND_BIND_GLOBAL：函式裡的變數變成頂層同名變數的參照，頂層沒有這個變數時建立 null。頂層變數就是 `{main}` 的 local，`Program` 只記名稱到 local 的對照表。`{main}` 從沒提過的名稱放在當次執行自己的表裡，宿主以 `WithGlobal` 提供的同名值在第一次用到時匯入，所以只在函式裡出現的全域變數也看得到宿主的值。`unset($a)` 與 `$a = &$other` 只改函式裡的綁定。在頂層寫 `global $x` 只會讓未定義的 `$x` 變成 null。
- **static 變數** 的值放在當次執行的表裡，以函式和變數為鍵，執行結束時釋放，`Program` 不留任何一次執行的值。同一個 `Program` 的多次執行各自從初始值開始，並行執行互不相見（`internal/runtime/vm_stage6_test.go` 與 `w17_stage6_test.go` 各以 16 個 goroutine 同時執行同一個 `Program`）。PHP 對字面值初始值只用 ZEND_BIND_STATIC，對其他運算式用 ZEND_BIND_INIT_STATIC_OR_JMP 加 ZEND_BIND_STATIC。編譯器兩種都產生後者的形式，因為字面值在第一次執行時求值會得到同樣的值。初始值拋出錯誤時變數保持未初始化，下一次呼叫重新求值。初始值裡又呼叫同一個函式時，內層先完成初始化，外層算出的值被丟棄（`static_recursion` 的 `init_reenters`）。
- **不定參數** 不占參數暫存器：bytecode 的 Params 只算前面的固定參數，多出的引數照舊留在 frame 裡（backtrace 本來就要顯示它們），RecvVariadic 把它們和多出的具名引數收成陣列。少傳引數時的訊息照 zend_missing_arg_error，以固定參數判斷 `exactly` 或 `at least`，所以 `function f($a, $b, ...$rest)` 少傳時是 `exactly 2 expected`。
- **具名引數與展開** 的呼叫在引數之間就要檢查，所以這種呼叫的每個引數求值後立刻送出（InitCall、逐個 Push 或 SendUnpack、CallPending），不像位置引數那樣全部求值完才 Push。PHP 的錯誤時機因此相同：`f(a: g(), nope: h(), b: k())` 在 `h()` 執行後、`k()` 執行前拋出 `Unknown named parameter $nope`。引數是單純變數時由 Push 自己讀（PushLoad），名稱的檢查在讀取之前，所以名稱錯誤時不會先印未定義變數的警告。引數是元素時先讀取才檢查，和 PHP 的 FETCH 在 SEND 之前相同（`fatal_named_unknown_variable_arg` 與 `fatal_named_unknown_element_arg`）。
- **略過的參數** 照 zend_handle_undef_args：具名引數跳過的參數在引數堆疊上留下空位，進入函式後由 ParamDefault 當成沒傳來求值，預設值的警告帶參數那一行，並照樣進入預設值快取。空位的參數沒有預設值時，在被呼叫函式的 frame 裡拋出 `ArgumentCountError: f(): Argument #N ($name) not passed`，backtrace 的那一格顯示 NULL。PHP 在 ZEND_CHECK_UNDEF_ARGS 處理空位，這條指令帶最後一個引數的行號，呼叫本身帶呼叫那一行。為了讓跨行的呼叫逐位元組相同，編譯器在 CallPending 前放一條帶最後引數行號的 Checkpoint，被呼叫函式還在填空位時，backtrace 用它的行號。
- **展開與參照** 照 ZEND_SEND_UNPACK：展開的是變數，而且有元素要傳給傳參照的參數時，元素在變數自己的陣列裡變成參照，陣列被其他變數共用時先分離。展開的是函式回傳值、字面值或元素讀取的結果時，參照建立在暫存的陣列上，原本的陣列不變（`unpack_by_ref`）。字串 key 走具名引數的路徑，之後再出現整數 key 是 `Cannot use positional argument after named argument during unpacking`。
- **PHP 編譯呼叫時認不認得函式**會影響行號。函式宣告在呼叫之後、函式呼叫自己、namespace 裡未限定的名稱，或引數排在展開之後時，PHP 還不知道被呼叫的是誰（zend_compile_call 在函式表裡找不到已完成的函式），這時單純變數的引數會帶引數列的行號，也就是第一個引數最左邊那個運算元的行，未定義變數的警告就報在那一行。編譯器以宣告順序重現這個判斷（`calleeKnown`），位置引數的呼叫也一併照做，這在前幾個階段是和 PHP 不同的（`call_callee_declared_later`）。
- **暫存器不留值**：BindStatic 與 RecvVariadic 後面的 Bind 都把值移出暫存器，具名的 Push 把暫存器裡的參照移交給呼叫，所以不管 liveness 有沒有執行，static 變數與不定參數的陣列都只有一個持有者（`TestStage6InstructionsEmptyTheirRegisters` 用跳過 liveness 的函式檢查）。函式回傳時 Return 把暫存器裡的參照換成它的值。
- **補上第三階段的缺口**：函式表記錄每個參數是否傳參照。格式 1.6 的驗證器追蹤哪些 Value 暫存器可能存放參照，拒絕以 Call 把參照送給記錄為傳值的參數。以名稱呼叫（CallValue）與 CallPending 在執行期把送給傳值參數的參照換成值。

獨立審查先後由兩位審查者進行，都只拿到需求與程式碼。第一位（agy 的 Opus）跑了 148 個 PHP 探測後額度用完，沒有交出報告。重跑它留下的探測，147 個和 PHP 相同，剩下 1 個用到本來就不支援的 `[&$x]`。Codex 在這台機器上沒有符合條件的模型。第二位（內建的 Opus，全新的脈絡）另外跑了 183 個探測（arm64 映像，另有 20 個在 386 映像）、13 個手寫 bytecode 程式與逐套件的 race 檢查，沒有 P0。找到的問題都已修正並加上修正前會失敗的回歸測試，修正前的輸出在 [stage6/red-review-fixes.txt](../implementation/evidence/W-17-vm/stage6/red-review-fixes.txt)：

- **CallValue 能取走具名引數**（P1，只有手寫 bytecode 能觸發）。驗證器把帶名稱的 Push 算成引數堆疊上的一筆，CallValue 可以把它當引數取走。但被不定參數收下的名稱在執行期不會留下待處理的引數，CallValue 於是取走了下面那一筆，也就是呼叫者自己那次呼叫的引數，接著的 SendUnpack 還會以負的位置查表而讓這次執行以內部錯誤結束。現在格式 1.6 的驗證器不讓 CallValue 與 HostCall 取用帶名稱的引數，只有 CallPending 能收，SendUnpack 也先檢查引數堆疊沒有低於這次呼叫的起點（`TestNamedArgumentIsNotTakenByACallByName`）。
- **傳值的不定參數收到參照**（P2，同樣只有手寫 bytecode）。把 Location 或 MakeRef 的暫存器送給傳值不定參數時，`$rest` 陣列裡放的是呼叫者變數的參照，寫入 `$rest[0]` 會改到呼叫者的變數。RecvVariadic 現在對傳值的不定參數取參照的值（`TestByValueVariadicReceivesValues`）。
- **和呼叫同一行宣告的函式被當成 PHP 不認得**（P2，位置引數呼叫的回歸）。`function f($a, $b) {} f(1,\n$u);` 的警告應該在變數那一行。HIR 沒有欄位資訊，現在同一行的宣告一律視為在呼叫之前，這是這種寫法實際的順序（`call_callee_known_lines`）。
- **引數列的行號有兩種情況沒算對**（P3）。第一個引數是具名引數時要用名稱那一行，HIR 的引數現在記下這一行。第一個引數是 parser 折疊過的字串串接時要用折疊後的行（`FoldLine`）。heredoc 當第一個引數的情況仍然不同，列在已知缺口。
- **把不是變數的值以名稱或不定參數傳給傳參照的參數**（P3）仍是 `Compile` 的不支援回報，和位置引數在前幾個階段的做法相同，列在已知缺口。

Codex 的審查額度在 PR 開出時已用完，依本階段的規則改由另一位獨立審查者檢查上述修正（4245736..0ebd83e）。agy 仍沒有額度，Codex 沒有符合條件的模型，所以由內建的 Opus 在全新的脈絡進行：246 個探測在 arm64 映像、38 個在 386、5 個在 amd64，另有 7 個手寫 bytecode 測試，並把各項修正逐一拿掉，確認對應的回歸測試會失敗。沒有 P0、P1 或 P2，三個 P3：

- **鍵值陣列當第一個引數時的引數列行號**。Zend 的陣列元素節點把值放在鍵前面，所以 `['k'\n=>\n1]` 的行是值那一行，Phego 取了鍵那一行。這在第一輪審查前就不同，現在往下找最左邊的運算元時，陣列元素先走值（`call_callee_known_lines` 的 `later_keyed`）。
- **HostCall 不能取用具名引數的規則沒有測試**。把那幾行拿掉，測試照樣通過。已在 `internal/bytecode/format16_test.go` 補上。
- **行號由下一個 token 決定的引數**。第一個引數是 `__LINE__`、`__FILE__` 這類 magic constant，或名稱是 `array`、`list`、`fn`、`function`、`match` 的具名引數，而且後面的逗號或冒號在下一行時，PHP 用的是下一行。這在 main 上就不同，列在已知缺口。

測試程式加到 384 個（新增 55 個 `global_*`、`static_*`、`variadic_*`、`unpack_*`、`named_*`、`call_callee_*` 與對應的 `fatal_*`），三個 profile 各 1,152 項全部和 PHP 8.5.12 逐位元組相同。

## 階段七 A

第七階段分三段交付：A 把 W-13 的物件模型接上 VM，B 是 closure、箭頭函式與 first-class callable，C 是 try／catch／finally 與例外物件。這一節是 A。

格式升到 1.7，新增類別表、函式的旗標與宣告型別，以及二十個指令。1.0 到 1.6 的檔案照樣能載入，其中出現 1.7 的內容時以 `ErrInvalid` 拒絕並指出需要 1.7。類別表與操作數規則在 [W-16 文件](W-16-bytecode.md)。物件的語意全部由 W-13 的 runtime 操作決定（`internal/runtime/object_*.go`），VM 只負責指令、求值順序與名稱解析。發現 W-13 和 PHP 不同的地方修在 W-13，下面會列出。

### 分工與資料歸屬

- **`Program` 只有唯讀的類別表**（`vmClassDecl`）：名稱、旗標、成員，以及存放方法本體與常數運算式的函式索引。
- **每次執行自己建立類別**（`vmClass` 與 W-13 的 `class`）。宣告指令執行時，或 `{main}` 開始前（PHP 提早綁定的類別），才從類別表建出來，登錄在當次請求的 heap。物件、static 屬性、類別常數求值後的值、條件式宣告選到的那個類別，都只存在於這次執行。`Program` 沒有任何欄位指向它們，同一個 `Program` 由 16 個 goroutine 同時執行互不相見（`TestW17Stage7StateBelongsToTheRun`，以 `-race` 執行）。
- 類別描述目前沒有跨請求共用。共用可以省掉每次請求重建的成本，但屬性預設值若是常數運算式，要到執行期才知道值，共用的描述就得拆成唯讀與當次兩層。這留給編譯快取的工作包（W-23），列在已知缺口。

### 宣告

- **提早綁定**照 zend_compile_class_decl：頂層、沒有介面也沒有 trait、沒有父類別或父類別已經綁定的類別，在檔案執行前就存在（HIR 的 `Class.Hoisted`，bytecode 的 ClassHoisted）。有 `__toString` 的類別會隱含實作 Stringable，所以不會提早綁定，和 PHP 相同。其他類別編譯成 DeclareClass，執行到才宣告，條件式宣告因此自然成立。
- **繼承規則在宣告當下檢查**（`vm_link.go`，對應 zend_do_link_class）：final、static 與非 static 互換、可見度降低、簽章相容（參數逆變、回傳協變，型別以當時存在的類別判斷）、還沒實作的抽象方法、常數的 final 與來源衝突、trait 的 insteadof／as 與衝突。訊息與行號照 PHP。lowering 對提早綁定的類別已經在編譯期做同樣的檢查；執行期這一套讓條件式宣告、介面與 trait 的類別，以及不是編譯器產生的 bytecode，都受到檢查。
- PHP 8.5 對不是例外的 fatal 也印 stack trace（fatal_error_backtraces）。執行期宣告失敗的 fatal 因此在位置後面接 `Stack trace:`。
- 編譯期才報的三種宣告錯誤（抽象方法有本體、介面方法不是 public、介面宣告屬性）由編譯器回報成 PHP 的編譯錯誤。
- **屬性預設值與類別常數**：字面值直接放進類別表。其他常數運算式編譯成沒有參數的函式，在宣告它的類別範圍裡執行。常數在第一次被讀到時求值並記在當次執行；屬性預設值在類別第一次建立物件或第一次用到 static 屬性時求值（PHP 的 zend_update_class_constants）。

### 呼叫

- **PHP 寫出來的方法呼叫用 VM 自己的 frame**，和函式呼叫一樣，所以 PHP 的遞迴不會加深 Go 的堆疊。frame 多了 `$this`、宣告範圍（`self` 與可見度判斷用）與被呼叫的類別（`static` 用）。
- **runtime 在指令中途回頭呼叫 PHP 時跑巢狀迴圈**（`vmState.invoke`）：解構子、magic method、`__toString`、常數運算式。巢狀深度上限 12,000 層，超過時拋出 PHP 在 C 堆疊用完時的 `Maximum call stack size ... reached. Infinite recursion?`。
- 因為指令執行到一半可能有 PHP 程式進出 frame，frame 物件與它的暫存器視窗改成不會搬動：frame 物件依深度重複使用，三個堆疊（值、位置、元素）滿了就接新的區塊而不是整塊搬家。
- **被呼叫者要到執行期才知道**，所以引數的送法由被呼叫函式的宣告決定（PushAuto、PushTemp、PushResult），對應 PHP 的 SEND_VAR_EX、SEND_VAL_EX、SEND_VAR_NO_REF_EX。
- **`new`** 照 ZEND_NEW：先建立物件，再呼叫建構子。沒有建構子時引數仍然求值後丟棄。
- **型別檢查在被呼叫函式裡做**，和 ZEND_RECV 一樣：接收參數的指令檢查它的型別，所以前面的參數已經進了變數、後面的預設值還沒求值，backtrace 與錯誤的行號因此和 PHP 相同。轉換規則用 W-13 的 `coerceTypedValue`，頂層函式和方法走同一套。strict_types 看呼叫端的檔案，回傳值看函式自己的檔案。runtime 自己發起的呼叫一律是 weak。
- 引數的 TypeError，PHP 在訊息後面接 `called in %s on line %d`，未捕捉時位置寫成 `and defined in`，這裡照做。

### 屬性

- 讀寫、`isset`、`unset`、取參照都呼叫 W-13 的操作。
- 寫入目標的求值順序照 zend_delayed_compile_var：先算目標裡的運算式，再算右邊，最後才逐層取目標。`$o->a->b = v`、`$o->a[k] = v`、`$a[k]->p = v`、`A::$s[k] = v` 這類混合路徑，用 FetchProp、FetchStatic 與原有的 FetchDim 接成一段取值序列，受元素位置規則保護。
- 複合指定與 `++`／`--` 拆成讀取、運算、寫入三條指令，讀取那一條帶著用途，容器不是物件時拋出 PHP 對應的錯誤。屬性不存在時，PHP 先發動態屬性的 Deprecated 再發 Undefined property，順序照做。
- **走訪物件**傳值時逐一讀取目前的屬性，迴圈中加入或改掉的屬性看得到，和 PHP 相同。傳參照時每個屬性變成參照。可見度以迴圈所在的範圍判斷。

### 生命週期

- 解構子不靠 Go finalizer。暫存器裡的物件一沒人用就釋放，解構子才會在 PHP 的時機執行。
- **超大函式也一樣**：原本暫存器數乘指令數超過上限的函式不做活性分析，暫存器要等被覆寫才釋放，陣列看不出差別，物件的解構子卻會延後。現在這種函式改用逐暫存器、記憶體用量和程式碼成線性的分析（`vmLivenessSparse`）。`TestW17Stage7LargeFunctionDestructorTiming` 把解構時機的 fixture 塞進這種大小的 `{main}`，輸出仍和 PHP 相同；把新的分析關掉，其中三個會失敗。
- 沒被使用的呼叫結果由編譯器加 Drop 立刻釋放（PHP 的 ZEND_FREE）。
- **請求結束**時 `{main}` 的變數交給執行框架當成全域符號表，由 W-14 照 PHP 的順序處理：只被全域變數持有的物件依相反順序解構，其餘物件再依建立順序解構。static 變數、static 屬性與類別常數是之後才釋放的儲存空間，不會搶在前面。

### 效能

熱路徑的候選做法都在同一個測試執行檔裡量過才選定。

| 項目 | 採用 | 量到的結果 |
|---|---|---|
| 屬性讀寫 | 每條指令一個當次執行的 inline cache：記下物件的類別、所在範圍與屬性的位置。命中時直接讀寫宣告屬性的位置，條件不符就走 W-13 的完整操作 | `$o->n = $o->n + 1` 的迴圈每圈由約 428 ns 降到約 186 ns |
| 方法查找 | 同一個 cache 記下解析到的方法 | 省掉每次呼叫的名稱轉小寫與查表 |
| 呼叫的附帶資料 | 只有具名引數或略過的參數才配置 | 方法呼叫由每次 96 B、1 次配置降到 0 |
| frame | 逐欄位寫入、指標沒變就不寫 | 整個結構一次指定會經過 GC 的 bulk write barrier，`fib` 比 main 慢 10.6%。改完後慢 3.2%，兩次審查的修正後再量是快 2.0% |

cache 只存當次執行的類別描述指標與位置編號，不存值，也不放進 `Program`。分派迴圈多了二十個 case。和 main（1374780）交替各跑 6 輪 `BenchmarkVMDispatch/*/switch`，兩次審查修正後的最後一輪，五個工作量都比 main 快：算術 16.4%、分支 13.2%、陣列 7.9%、字串 2.5%、遞迴的 `fib` 2.0%，6 輪的範圍不重疊。原始輸出在 [stage7a/bench-main.txt](../implementation/evidence/W-17-vm/stage7a/bench-main.txt)、[stage7a/bench-stage7a.txt](../implementation/evidence/W-17-vm/stage7a/bench-stage7a.txt) 與 [stage7a/bench-objects.txt](../implementation/evidence/W-17-vm/stage7a/bench-objects.txt)。

### 修在 W-13 與 lowering 的地方

- `__get` 回傳的值若對應一個被 `unset` 的 typed 屬性，PHP 會檢查它能不能指定給那個型別，不行就拋出 `Value of type ... returned from ...::__get() must be compatible with unset property ...`。W-13 原本直接回傳（`object_properties.go`）。
- 物件轉成 int 或 float 時發出 `Object of class X could not be converted to int`，結果是 1（`ops_php8512.go`）。
- 透過參照指定時，strict 與否改由 VM 傳入實際的模式，原本一律當成 strict。
- lowering 的 `Access level to ... must be public (as in class X)`：父類別是 public 時 PHP 不加 `or weaker`。
- 函式隱含的 return 改用右大括號那一行（frontend 記下區塊的結束行）。這原本列在已知缺口，`never` 與「沒有回傳值」的 TypeError 讓它看得出差別。

### 獨立審查

審查者（內建的 Opus，全新的脈絡）只拿到需求與程式碼。他寫了 488 個 PHP 探測程式，全部在 arm64 映像對照，另有 50 個在 386、21 個在 amd64。他也用 32 個 goroutine 同時執行同一個 `Program` 檢查隔離（`-race`），手寫約 45 個惡意 bytecode 映像，並測試取消與深層巢狀。請求之間沒有外洩，驗證器沒有被繞過的 Go panic。找到的問題如下，都已修正並補上修正前會失敗的回歸測試，修正前的輸出在 [stage7a/red-review-fixes.txt](../implementation/evidence/W-17-vm/stage7a/red-review-fixes.txt)。

- **請求結束時 panic**（P0）。一個全域物件持有另一個全域物件（`$a->o = $b`）時，關機流程在移除元素後用舊的索引讀符號表，Go panic 直接傳到宿主。這段是 W-06 的程式，物件接上 VM 後才走得到。現在每次都重新檢查索引（`execution_destruct.go`、`heap.go`）。
- **解構子裡建立同類別物件會撐爆 Go 堆疊**（P0）。巢狀深度原本在 frame 收掉之前就減掉，釋放 frame 的值又觸發解構子，深度永遠數不到。現在算到這次呼叫的 frame 都釋放完為止，上限 12,000 層，超過時拋出 PHP 的 `Maximum call stack size` 錯誤（`TestW17Stage7NestedCallbacksAreBounded`）。
- **關機時的解構子呼叫用了 `global` 的函式會以內部錯誤結束**（P0）。`{main}` 的變數那時已經交給執行框架，`global` 現在改從那張符號表找。
- **runtime 包過的錯誤沒有變成未捕捉的錯誤**（P1）。`__get`、`__toString` 裡拋出的錯誤經過 W-13 的回呼邊界後，少了 `Uncaught` 與 stack trace，還被回報成內部錯誤。
- **`$o->typed = &$var` 與 `A::$typed = &$var` 沒有檢查型別**（P1）。現在由 PropSet／StaticSet 的 MemberBindRef 模式處理，值先依屬性的型別檢查，參照再登記為這個屬性的來源。
- **在 `?int` 這類屬性裡自動建立陣列**（P1）。`$o->i[] = 1` 現在拋出 `Cannot auto-initialize an array inside property`。這原本列在已知缺口。
- **建構子沒有完成的物件仍被解構**（P1）。建構子拋出錯誤、`exit`，或引數求值失敗時，PHP 不會呼叫這個物件的解構子，現在照做。這也原本列在已知缺口。
- **只被呼叫引數持有的物件太早解構**（P2）。未捕捉錯誤的 backtrace 持有每個 frame 的引數，PHP 因此先印錯誤才解構它們。現在錯誤回報後才釋放。
- **可見度與訊息**（P2）：兄弟類別重新宣告的 protected 屬性可以從共同祖先的其他子類別存取（W-13 改用最初宣告它的類別判斷）。private 常數不被繼承。`static::m()` 不套用「呼叫範圍自己的 private 方法優先」的規則。`parent::__construct()` 沒有父建構子時是 `Cannot call constructor`。
- **trait 組合的檢查**（P2）：類別方法與 trait 的抽象方法簽章不相容、別名指向不存在的 trait 或方法、同名方法來自兩個 trait 卻沒有指明、trait 與類別的屬性定義衝突，現在都是 PHP 的 fatal。
- **`++`／`--` 超出整數範圍**（P2）：typed int 屬性拋出 `Cannot increment property ... past its maximal value`，原本的訊息是指定 float 失敗，`--` 在最小值甚至沒有錯誤。
- **其他**（P2）：不定參數的型別錯誤在 backtrace 裡把第一個引數印成 NULL。常數運算式的 frame 印成 `[constant expression]()`。`clone($x)` 寫成呼叫的形式、`#[AllowDynamicProperties]`、`foreach (... as $o->p)`、`isset($this)` 原本被拒絕，現在可以執行。宣告和內建類別同名的類別回報 PHP 的 `Cannot redeclare class stdClass`。手寫 bytecode 不能再宣告 stdClass 或 Stringable，型別字串也要通過驗證。
- 審查建議的效能改進採用了一項：`kill` 遇到純量直接略過，不清空也不呼叫釋放。其餘建議（類別描述跨請求共用、動態屬性的快速路徑、`new` 用每個類別的預設值樣板、型別遮罩）列在已知缺口。

審查留下、這一段不修的差異都列在已知缺口。回歸 fixture 共 47 個（`review7a_*` 與 `fatal_review7a_*`）。

#### 第二次審查

Codex 的審查額度在 PR 開出時已用完，依本階段的規則改由另一位獨立審查者（內建的 Opus，全新的脈絡）檢查第一次審查之後的修正（eb00fae..f97a4d7）。他跑了 297 個 PHP 探測程式（arm64 映像）、33 個手寫 bytecode 的執行、32 個 goroutine 各 20 次的隔離與 race 檢查。請求之間沒有外洩，手寫 bytecode 沒有造成 Go panic。找到的問題如下，都已修正並補上修正前會失敗的回歸測試，修正前的輸出在 [stage7a/red-review2-fixes.txt](../implementation/evidence/W-17-vm/stage7a/red-review2-fixes.txt)。

- **釋放很長的物件鏈會撐爆 Go 堆疊**（P0，修正前就有）。一百萬個節點的鏈結串列釋放時，每個節點在 Go 堆疊上多一層，宿主行程直接結束。現在釋放的巢狀超過 512 層時，沒有解構子要跑的物件排進佇列，由最外層依序處理。有解構子的物件仍然巢狀執行，解構子才會在 PHP 的時機跑，深度由巢狀呼叫的上限管。PHP 8.5.12 自己在這個長度會 segfault，所以這項用 Go 測試（`TestW17Stage7LongObjectChainIsFreed`），不是對照 fixture。
- **trait 抽象方法的 `self` 與 `parent`**（P1，第一次修正造成）。`trait T { abstract function m(self $x): self; }` 由類別以 `m(C $x): C` 實作時被當成簽章不相容。trait 簽章裡的 `self` 與 `parent` 現在以使用它的類別解析。static 不一致時改用 PHP 的 `Cannot make static method T::m() non static in class C`。
- **typed 屬性的自動建陣列檢查套用得太廣**（P2，第一次修正造成）。PHP 只在為了寫入元素而取屬性時檢查，`$o->i[0] .= "x"` 與 `$o->i[0]++` 不在其列。屬性被 `unset` 而類別有 `__get` 時先走 `__get`，readonly 屬性先報它自己的錯誤。`false` 也算會被自動轉成陣列的值。未初始化的 typed 屬性做複合寫入時，報 `must not be accessed before initialization`。
- **`++` 的範圍錯誤**（P2，第一次修正造成）。`int|string` 屬性裡的數字字串加到變成 float 是普通的指定，只有原本是 int 的值超出範圍才報錯。
- **引數求值失敗的 `new`**（P2）。類別沒有建構子時，`new A(nope())` 的物件也算建構失敗，不呼叫解構子。
- **關機時的 `global` 看不到宿主給的全域變數**（P2，第一次修正造成）。`{main}` 沒有用到的名稱，現在和執行期間一樣從宿主的值建立。
- **protected(set) 的檢查只修了讀取**（P2）。寫入、`unset`、取參照與 `++` 現在也以最初宣告屬性的類別判斷。
- **`Cannot call constructor`**（P2）。任何類別參照（`A::`、`self::`、`static::`、`parent::`）以字面的 `__construct` 呼叫沒有建構子的類別都報這個錯誤，而且先於 `__call` 與 `__callStatic`。名稱是變數時則是 `Call to undefined method`。private 的父類別建構子報 `Cannot call private A::__construct()`。
- **透過參照寫入 typed 屬性一律用嚴格模式**（P2，修正前就有）。`$o->i = &$arr[0]; $arr[0] = "3";` 在沒有 `strict_types` 的檔案應該轉成 int。陣列元素、`foreach` 與參照的寫入現在帶著寫入檔案的模式。
- **其他**（P3）：對 null 綁定屬性參照的訊息是 `Attempt to modify property`。`empty($this)` 在 static 方法裡回傳 true。父類別的 private 常數不再和 interface 的同名常數衝突。backtrace 持有的引數包含陣列，陣列裡的物件也在錯誤回報後才解構。backtrace 持有的值在錯誤沒有被回報時也會釋放。

第二次審查留下、這一段不修的差異列在已知缺口。回歸 fixture 共 39 個（`review7b_*` 與 `fatal_review7b_*`）。

測試程式加到 732 個（新增 262 個 `class_*`、`object_*`、`method_*`、`prop_*`、`type_*`、`magic_method_*` 與對應的 `fatal_*`，以及兩次審查的 86 個回歸 fixture），三個 profile 各 2,196 項全部和 PHP 8.5.12 逐位元組相同。

### 公開介面沒有變

執行期宣告類別失敗是 PHP 的 fatal，但 `PHPErrorKind` 沒有對應的種類，`Diagnostic` 也沒有欄位放 fatal 後面的 stack trace。改公開介面要先經專案負責人同意，所以這一段先以 `CompileError` 回報這種錯誤，log 管道的那一筆不含 trace。兩者都列在已知缺口，等決定。

## 階段七 B

第七階段的第二段：closure、`use`、箭頭函式、first-class callable 與 `Closure` 類別的方法。格式升到 1.8，新增四個指令（Closure、BindLexical、CallableConvert、ArgByRef）、Return 的一個 Aux、函式的兩個旗標與捕捉清單。四個指令都沒有現有指令能組合出來：沒有指令能建立帶函式索引的物件、把變數交給另一個物件持有、把已開始的呼叫換成值，或在送出引數前查詢被呼叫者的宣告。1.0 到 1.7 的檔案照樣能載入，其中出現 1.8 的內容時以 `ErrInvalid` 拒絕並指出需要 1.8。操作數規則在 [W-16 文件](W-16-bytecode.md)。

### 資料歸屬

- **`Program` 只有 closure 的函式本體與捕捉清單**。本體是帶 FuncClosure 的函式，捕捉清單記下每個 `use` 變數進入哪個 local、傳值還是傳參照。兩者唯讀，可以由多個 goroutine 共用。
- **Closure 物件屬於當次執行**。它是 W-13 的物件（類別 `Closure`：final、不能 `new`、不能有動態屬性），另外帶一份 closure 資料：函式、綁定的 `$this`、類別範圍、被呼叫的類別、捕捉到的值、closure 自己的 static 變數。這份資料和物件同一次配置，隨物件釋放。`Program` 沒有任何欄位指向它。`TestW17Stage7BStateBelongsToTheRun` 以 16 個 goroutine 各 50 次同時執行同一個 `Program`（`-race`），每次的 static 計數、傳參照捕捉與綁定的物件都從頭開始。
- **closure 的 static 變數放在 Closure 物件裡**，同一個宣告建立的兩個 closure 各有一份。由函式或方法做成的 closure（`f(...)`、`Closure::fromCallable`）沒有自己的一份，和原本的函式共用，所以 `f(...)` 與直接呼叫 `f()` 看到同一個計數。

### 建立與捕捉

- **建立**照 ZEND_DECLARE_LAMBDA_FUNCTION：closure 帶走目前 frame 的類別範圍與被呼叫的類別。frame 有 `$this` 而且 closure 不是 static 時綁定 `$this`。
- **捕捉**照 ZEND_BIND_LEXICAL，每個 `use` 變數一條 BindLexical，行號是那個變數所在的行，所以 `use` 換行寫時未定義變數的警告報在 `use` 那一行。傳值捕捉在建立當下複製值並發出未定義的警告。傳參照捕捉把變數變成參照，未定義時建立 null、不警告。
- **箭頭函式**的自動捕捉由 lowering 照 find_implicit_binds 算出，外層變數未定義時不警告，closure 裡的變數保持未定義，要到讀取時才警告。PHP 會把只在內層箭頭函式出現的名稱也列進外層的清單（例如內層的參數），這些名稱在外層沒有變數，編譯器略過它們。
- **進入 closure** 時，frame 直接從 Closure 物件拿到捕捉的值：傳值的複製一份，傳參照的綁上同一個參照。清單在編譯時決定，進入時是一個固定長度的迴圈，不查名稱也不多跑指令。
- **複製**（`clone`、`bind`、`bindTo`）照 zend_array_dup 處理變數：值多一個持有者，沒有其他持有者的參照換成它的值。所以外層變數還在時，複本和原本共用傳參照捕捉；外層變數已經 `unset` 時，複本拿到獨立的一份。static 變數也照這條規則複製目前的值。

### 呼叫

- closure 的呼叫走七 A 的路徑：InitMethod（callable）記下被呼叫者，引數依被呼叫函式的宣告送出，CallPending 進入 frame。frame 多一個欄位持有 Closure 物件，回傳時在變數與 `$this` 之後釋放（zend_leave_helper 的順序），所以執行中把最後一個指向 closure 的變數蓋掉，closure 也活到這次呼叫結束。
- **callable 的值**在同一處解析（`resolveCallable`）：Closure 物件、有 `__invoke` 的物件、函式名稱字串、`'A::m'`、`[$o, 'm']`、`['A', 'm']`，包含 `__call` 與 `__callStatic` 的退路。七 A 的已知缺口「透過字串或陣列呼叫方法」因此補上。錯誤訊息分兩套：動態呼叫照 ZEND_INIT_DYNAMIC_CALL，`Closure::fromCallable` 照 zend_is_callable_ex。
- **first-class callable** 照 PHP 的編法：先像一般呼叫那樣開始（InitCall、InitMethod、InitStatic），再由 CallableConvert 把這個還沒送引數的呼叫換成 Closure。找不到函式、方法不可存取等錯誤因此在建立 closure 的那一行拋出，不是等到呼叫。對 closure 寫 `$f(...)` 得到同一個物件。
- **把元素或屬性傳給傳參照的參數**：被呼叫者要到執行期才知道，所以編譯器先用 ArgByRef 問「這個位置要不要參照」（ZEND_CHECK_FUNC_ARG），再分支成以寫入方式取元素並送出參照，或讀值送出。兩條分支只會執行一條，元素裡的運算式不會求值兩次。這補上七 A 的已知缺口，具名引數與含 nullsafe 的元素仍照舊。

### `Closure` 的方法

`bind`、`bindTo`、`call`、`fromCallable` 與 `__invoke` 由 VM 自己實作，不經過 PHP 的 frame。

- **能不能綁定**照 zend_valid_closure_binding，依序檢查並發出 PHP 的警告後回傳 null：static closure 不能綁物件、方法做成的 closure 不能綁到不相容的類別或解除 `$this`、用到 `$this` 的 closure 不能解除 `$this`、不能把範圍設成內建類別、函式或方法做成的 closure 不能換範圍。
- 綁了物件卻沒有範圍時，範圍是 `Closure` 類別本身，和 PHP 相同。
- **`call`** 不建立新的 closure：同一個 Closure 物件的函式以新的 `$this` 與它的類別當範圍執行，static 變數與捕捉的值和原本的 closure 共用。具名引數對應 closure 自己的參數。`call` 以傳值收引數，closure 的參數若是傳參照，發出 `must be passed by reference, value given` 的警告後照值傳。
- 引數個數或型別不對時拋出的錯誤，backtrace 多一格 `Closure::bind(...)` 或 `Closure->bindTo(...)`。經由 `call` 或 `__invoke` 進入的 closure，它的 frame 在 backtrace 裡照 PHP 顯示成由內部函式呼叫（`[internal function]`），下面接 `Closure->call(...)` 或 `Closure->__invoke(...)` 那一格；引數個數與型別的錯誤訊息也不帶呼叫位置。
- 這些方法本身也能當 callable：`Closure::bind(...)`、陣列 `[$f, 'bindTo']` 接 `(...)`、`'Closure::bind'`。具名引數對應各方法的參數名稱（`closure`、`newThis`、`newScope`、`callback`）。`newScope` 收到 int、float 或 bool 時，在非 strict 的檔案照 PHP 轉成字串當類別名稱。
- `Closure::getCurrent()`（PHP 8.5 新增）回傳目前正在執行的 closure，不在 closure 裡時拋出 `Current function is not a closure`。

### 生命週期

- 捕捉的值、綁定的 `$this` 與 static 變數都是 Closure 物件的持有者，循環回收會沿著它們走（zend_closure_get_gc）。`$this->cb = function () { ... $this ... }` 形成的循環因此要等回收或請求結束才解構，沒有循環的 closure 一被丟掉，捕捉的物件立刻解構。不靠 Go finalizer。
- 暫存器裡的 closure 用完就釋放。`TestW17Stage7BLargeFunctionClosureLifetime` 把六個生命週期的 fixture 塞進大到要用逐暫存器活性分析的 `{main}`，輸出仍和 PHP 相同。

### 其他照 PHP 的地方

- closure 的名稱照 PHP 8.4 之後的寫法：`{closure:/w/cases/x.php:3}`、`{closure:f():3}`、`{closure:A::m():3}`，closure 裡的 closure 以外層 closure 的名稱當前綴（`{closure:{closure:A::m():3}:4}`）。lowering 原本一律往外找到具名函式，已修正。
- 兩個不同的 Closure 物件只有在都是由同一個函式或方法做成、綁定的物件與類別也相同時才相等，其他情況不可比較（zend_closure_compare）。`(array) $closure` 得到只有它自己一個元素的陣列。
- `fn &() => 運算式` 回傳的不是變數時，每次呼叫發出 `Only variable references should be returned by reference`。一般函式的回傳參照仍不支援。
- 型別宣告 `callable` 現在認得程式自己宣告的函式名稱。W-13 的檢查原本看不到 VM 的函式表，一律當成不是 callable。

### 獨立審查

測試案例與審查都照派工規則逐層嘗試。OpenCode 的指令在這台機器上失敗，Copilot 的月額度用完，agy 的 Opus 額度用完，Codex 沒有符合條件的模型，所以測試案例由內建的 Haiku 撰寫（每個檔案都在固定映像跑過，再由主要作者逐一對照），審查由內建的 Opus 在全新的脈絡進行，只拿到需求與程式碼。

審查者跑了 548 個 PHP 探測程式（arm64 映像），另外檢查了手寫的惡意 bytecode、16 個 goroutine 的隔離與 race。請求之間沒有外洩，沒有 Go panic，沒有 P0。找到的問題如下，都已修正並補上修正前會失敗的回歸測試，修正前的輸出在 [stage7b/red-review-fixes.txt](../implementation/evidence/W-17-vm/stage7b/red-review-fixes.txt)。

- **closure 當屬性預設值以內部錯誤結束**（P1，這次造成）。`class A { public $p = static function () {}; }` 原本在 `Compile` 被拒絕，closure 能編譯之後走到執行期，預設值是物件而無法存成快照。現在 `Compile` 帶位置拒絕，列在已知缺口。類別常數、全域 `const` 與參數預設值裡的 closure 可以執行。
- **沒有類別範圍時 `self`／`parent`／`static` 的訊息**（P2）。`::class` 是 `Cannot use "self" in the global scope`，其他用法是 `Cannot access "self" when no class scope is active`，原本兩種都印成另一句。`$x instanceof self` 的左邊不是物件時 PHP 不去找類別，結果是 false，原本拋出錯誤。這些在 closure 之前走不到。
- **`Closure::fromCallable` 不認得相對名稱與呼叫者的 `$this`**（P2）。`'self::m'`、`'static::m'`、`'parent::m'` 現在以呼叫者的範圍解析並發出 `Use of "self" in callables is deprecated`。在物件方法裡以 `'A::m'` 指名非 static 方法時，呼叫者的 `$this` 跟著過去。
- **範圍內的寫法到執行期才被拒絕**（P2）。對 `__call` 做成的 closure 呼叫 `call`、以 callable 指名 `Closure` 的方法、對這些方法用具名引數、`Closure::getCurrent()`，現在都能執行。
- **執行期才知道名稱的內建函式被當成未定義**（P2）。`$f = 'strlen'; $f(...)` 與 `Closure::fromCallable('strlen')` 原本拋出 PHP 的 `Call to undefined function`，看起來像程式自己的錯。現在以 Unsupported 結束。`callable` 型別接受內建函式的名稱，呼叫時才拒絕。這個問題在 main 的 `$f('abc')` 就有。
- **`Closure` 方法的 backtrace 沒有持有引數**（P2）。`Closure::fromCallable(new D)` 失敗時，D 的解構子在錯誤訊息之前就執行。現在 backtrace 的每一格都持有它的引數，釋放順序也照 PHP：先是 `call` 的物件，再是引數。
- **驗證器讓 closure 函式當類別常數或屬性的初始值函式**（P2）。手寫 bytecode 可以不經 Closure 物件直接進入 closure 的本體。現在類別成員的任何函式都不能是 closure 函式。
- **其他**（P3）：抽象方法以 callable 指名時先報 `Cannot call abstract method`。捕捉清單不能指向參數的 local（載入時拒絕，因為驗證器看不出參數存進哪個 local）。CallableConvert 不能接在 `new` 開始的呼叫後面。Closure 類別只在當次執行第一次建立 closure 時登記，不再每次查表。`$f($a[])` 這類把 `[]` 傳給執行期才知道的被呼叫者，原本是編譯器的內部錯誤（main 上的方法呼叫也是），現在 `Compile` 帶位置拒絕。

審查留下、這一段不修的差異都列在已知缺口。回歸 fixture 共 20 個（`closure_review_*`、`fatal_closure_review_*`、`fatal_callable_review_*`），另有 `internal/bytecode/format18_test.go`、`internal/runtime/vm_closure_test.go` 與 `internal/vm/compile_test.go` 的 Go 測試。CallableConvert 接在建構子呼叫後面的檢查沒有獨立的回歸測試：測試用的組譯器不能宣告類別，這一項只有審查者以引擎編譯再改寫映像的探測（`~/.cache/phego-work/review7b-1/tools/zz_hostile_test.go` 的 H4）。

#### 第二次審查

Codex 的審查額度在 PR 開出時已用完，依本階段的規則改由另一位獨立審查者（內建的 Opus，全新的脈絡；agy 仍沒有額度，Codex 沒有符合條件的模型）檢查第一次審查之後的修正（6de0461..5b71e39）。他跑了 292 個 PHP 探測程式（arm64 映像）、8 個 goroutine 各 30 次的隔離與 race 檢查，並把修正逐段拿掉確認測試會失敗（27 段裡 22 段被現有測試抓到）。沒有 P0，請求之間沒有外洩。找到的問題如下，都已修正並補上修正前會失敗的回歸測試，修正前的輸出在 [stage7b/red-review2-fixes.txt](../implementation/evidence/W-17-vm/stage7b/red-review2-fixes.txt)。

- **方法的本體可以用名稱當函式呼叫**（P1，main 上就有）。函式表原本只排除進入點與 closure，類別方法與初始值函式也登記了名稱，所以 `$f = 'pp'; $f()` 會直接執行某個類別的 private 方法 `pp`，沒有 `$this` 也沒有範圍。七 B 讓 `Closure::fromCallable` 與 `callable` 型別也走得到。現在類別成員的函式都不在名稱表裡。
- **經由 `Closure::call` 進入的 frame 漏放 closure**（P2，第一次修正前就有）。`$f->call(new D)` 的新物件只有這一個持有者時，釋放它會執行解構子，解構子的 frame 重用同一個 frame 物件，蓋掉還沒讀出的 closure 欄位，closure 與它捕捉的物件就留到請求結束。現在先取出 closure 再釋放 `$this`。
- **`Closure::fromCallable` 帶上呼叫者 `$this` 的條件太寬**（P2，第一次修正造成）。PHP 要求呼叫者的物件屬於呼叫者的範圍，而且那個範圍就是被指名的類別或它的子類別（zend_is_callable_check_class）。原本只看物件的類別。同一個條件成立時，被呼叫的類別是那個物件的類別，`static::class` 因此正確。
- **沒有父類別時 `parent` 的訊息**（P2）：除了 `::class` 以外是 `Cannot access "parent" when current class scope has no parent`。這在 main 的 trait 裡就不同。
- **`isset(self::$x)` 在沒有類別範圍時回傳 false**（P2）：PHP 先取類別，所以拋出錯誤。
- **字面的內建函式名稱到執行期才拒絕**（P2）：`'strlen'('abc')`、`'strlen'(...)` 與 `Closure::fromCallable('strlen')` 現在在 `Compile` 帶位置拒絕。名稱是執行期的值時仍在執行期拒絕。
- **其他**（P3）：相對名稱沒有可用的範圍時，`fromCallable` 的訊息照 PHP（`cannot access "self" when no class scope is active`）。callable 字串在最後一個 `::` 切開。對 `Closure` 方法做成的 closure，綁定失敗的警告印出方法自己的名稱，`__invoke` 會呼叫那個方法。以 `Closure::bindTo` 這類非 static 方法的名稱呼叫 `fromCallable` 時是 TypeError。

第二次審查留下、這一段不修的差異列在已知缺口。回歸 fixture 共 22 個（`closure_review2_*` 與 `fatal_closure_review2_*`），另有 `internal/vm/compile_test.go` 的三個編譯期拒絕。CallableConvert 接在建構子呼叫後面的執行期檢查仍沒有獨立的回歸測試。

測試程式加到 885 個（新增 153 個：82 個七 B 的 fixture、29 個自我探測、兩次審查的 42 個回歸 fixture），三個 profile 各 2,655 項全部和 PHP 8.5.12 逐位元組相同。

### 效能

候選做法在同一個測試執行檔量過，原始輸出在 [stage7b](../implementation/evidence/W-17-vm/stage7b)。量測都在本機（Apple M3）進行，只用來比較同一輪裡的做法，不是對外的效能數字。

| 項目 | 採用 | 量到的結果 |
|---|---|---|
| closure 資料的配置 | 和物件同一次配置 | 另外配置時建立一個 closure 是 3 次配置，合併後 1 次。十萬次建立由約 37.6 ms 降到 32.1 ms，帶三個捕捉的由約 48.3 ms 降到 42.3 ms（`bench-create-separate.txt` 對 `bench-create-shared.txt`） |
| 捕捉的值進入 frame | 進入時依編譯好的清單直接複製，不查名稱也不多跑指令 | 三個傳值捕捉的 closure 每次呼叫約 391 ns，沒有捕捉的約 301 ns，差的 90 ns 包含本體多出的三次讀取與加法。同樣三個值改用引數傳給一般函式，每次多約 151 ns（332 ns 對 182 ns） |
| closure 的呼叫 | 沿用七 A 的動態呼叫路徑，以物件上的一個欄位認出 Closure | 每次約 301 ns，和方法呼叫（約 285 ns）同級，比直接呼叫函式（約 182 ns）多約 120 ns。每次呼叫沒有配置。建立一個 closure 約 307 ns |

分派迴圈多了四個 case，Return 多一個 Aux 的判斷，進入 frame 時多看 closure 的兩個欄位。和 main（4c64be5）交替各跑 6 輪 `BenchmarkVMDispatch/*/switch`，中位數是算術 −2.1%、分支 −1.7%、字串 −0.2%、陣列 −1.2%、遞迴的 `fib` +0.8%，前兩項的 6 輪範圍不重疊，其餘重疊。七 A 的物件工作量（`BenchmarkW17Stage7`，各 3 輪）則慢 1.0% 到 1.9%：函式呼叫 +1.2%、方法呼叫 +1.0%、static 呼叫 +1.9%、建立物件 +1.5%，屬性讀寫 −0.5%，範圍大多不重疊。這是每次呼叫多出的欄位判斷與建立物件時多一次類別比較的成本，沒有再壓低。原始輸出在 `bench-main.txt`、`bench-stage7b.txt`、`bench-objects-main.txt` 與 `bench-objects-stage7b.txt`。

## 階段七 C

第七階段的第三段：`try`／`catch`／`finally`、`throw` 與例外物件。格式升到 1.9，沒有新增指令：bytecode 1.0 已有例外表（Catch 與 Finally 兩種 Handler）與 Throw、Leave、EndFinally，這一段把它們接上編譯器與 VM，只放寬驗證器的資料流規則。1.0 到 1.8 的檔案照樣能載入，其中只有 1.9 規則才合法的讀取以 `ErrInvalid` 拒絕並指出需要 1.9。規則在 [W-16 文件](W-16-bytecode.md)的「格式 1.9」。catch 的類別比對用現有的 Instanceof，沒有做布局量測的必要（分派的 `switch` 多三個 case，都不在熱路徑上）。

### 為什麼要 1.9

1.0 的規則是處理區塊入口不保證任何暫存器有定義，Leave 之後也一樣。PHP 的 `foreach` 主體裡有 `try` 時，迭代器暫存器必須活過 catch 與會先執行 finally 的 `continue`，這在 1.0 的規則下寫不出來。1.9 讓保護區間裡每一條指令之前都有定義的暫存器在處理區塊仍有定義，Leave 的目標則沿用最後一個 finally 結束時的定義。

### 和 W-14 的分工

W-14 的 `tryCatch` 以 Go 的 closure 表達 try 的主體與處理區塊。VM 的 PHP frame 不是 Go 的 frame，巢狀的 try 若各自呼叫一層 `tryCatch`，Go 的堆疊會跟著 PHP 的巢狀深度成長，所以 VM 改以例外表展開，沿用的是 W-14 的規則與資料：

- **分類**：只有 throw 會進處理區塊。`exit`、fatal、取消、輸出失敗、步數與內部錯誤照 W-14 的 completion 種類直接結束執行，不執行 finally，也不會被 catch 吞掉。
- **finally 的 return 取代待處理的結果**：try 的回傳值在進 finally 前就離開暫存器，由待處理的完成狀態持有（W-14 的 `ownReturn`）。finally 自己 return 時，被取代的回傳值當下釋放，被取代的例外被丟棄（ZEND_DISCARD_EXCEPTION）。
- **取代 throw 的 throw 保留前因**：finally 或展開途中的解構子丟出新例外時，原本的例外接在新例外的 previous 鏈尾端（zend_exception_set_previous），和 W-14 的 `replaceCompletion` 相同。
- **處理完就結束待處理事件**：W-14 的執行框架會記下最近一次 throw（`phaseCompletion`），`tryCatch` 在進入處理區塊前還原它。VM 進入處理區塊時做同一件事，否則下一個從解構子丟出的例外會被接上已經處理完的那一個。

### 例外類別與物件

- **類別清單由固定映像產生**（`internal/runtime/gen/throwables.php` 產生 `throwables_gen.go`）：Core 與 SPL 擴充裡實作 Throwable 的 26 個類別與各自的父類別。`Exception`、`Error` 與 `ErrorException` 有自己的成員，寫在 `vm_exception.go`，其餘只是繼承。`FiberError` 有自己的建構子，等 fiber。其他擴充的例外類別（`JsonException`、`DateException` 等）還沒有，`Compile` 照舊拒絕。
- **類別描述唯讀且跨請求共用**，和 `Closure` 一樣在套件初始化時建好。例外物件、trace 陣列、進行中的例外與 finally 的待處理狀態都屬於當次執行：物件在當次請求的 heap，待處理狀態在 frame 上，`Program` 沒有任何欄位指向它們。`TestW17Stage7CStateBelongsToTheRun` 以 16 個 goroutine 各 50 次同時執行同一個 `Program`（`-race`）。
- **建立物件時就記下位置**（zend_default_exception_new）：`new` 一個實作 Throwable 的類別時，不管有沒有建構子、建構子有沒有呼叫 `parent::__construct`，`file`、`line` 與 `trace` 都在建立當下寫入，所以位置是建立的地方，不是丟出的地方。
- **runtime 的 Go 錯誤在丟出時變成物件**：W-12、W-13 與 VM 的錯誤仍是 `*Throwable{Class, Message}`，指令回傳錯誤時由 `thrownObject` 建立對應類別的物件，位置與 trace 取自當時的指令。PHP 程式丟出的物件在穿過 Go 程式碼時包成 `*vmThrown`，回到指令後原物件繼續展開，不重建。W-14 以 completion 的 previous 表示的前因也在這裡接成物件的 previous 鏈。
- **trace 是真的陣列**：每格有 `file`、`line`、`function`，方法另有 `class` 與 `type`，以及 `args`。`php -n` 的 `zend.exception_ignore_args` 是關的，所以 `args` 持有引數，只被引數指到的物件會活到例外物件釋放為止。七 A、七 B 為了重現這個時機而另外持有引數的做法（`traceHeld`）換成持有例外物件本身。`getTraceAsString()` 與未捕捉的輸出都從這個陣列產生文字。
- **方法**是 `Closure` 那一套 native 方法的延伸：`__construct` 的引數照 zend_parse_parameters 轉換（弱型別模式下 null 發 Deprecated，錯誤的型別是帶 `Exception->__construct()` 內部 frame 的 TypeError），而且只有傳了訊息、不為零的 code 與 previous 才寫入，所以子類別以屬性預設值設定的 `$code` 不會被 `parent::__construct("m")` 蓋掉。`__toString` 從最舊的 previous 印到自己，中間以 `Next` 相接。
- **不能直接實作 Throwable、不能 clone、屬性的型別要和父類別一致**，訊息照 PHP。繼承內建例外的類別和 PHP 一樣在編譯時就綁定（父類別是內部類別），所以可以寫在使用它的程式碼後面。

### 編譯

照 zend_compile_try 的形狀：try 區塊以 Leave 結束；Catch 處理區塊先依序用 Instanceof 比對每個 catch 的類別（不存在的類別什麼都比不中，也不報錯），比中就把例外指定給變數並執行區塊，都沒比中就把同一個物件再 Throw 出去；Finally 處理區塊以 EndFinally 結束。`throw` 編成 Throw，當運算式用時也一樣，因為控制不會回來。

`break`、`continue` 與 `return` 離開 `foreach` 時，PHP 在跳躍或 RETURN 之前由內而外釋放迭代器（FE_FREE），中間依巢狀順序穿插 finally（zend_handle_loops_and_finally）。編譯器把「釋放迭代器，再前往目標」編成一小段程式，放在被釋放的最外層迴圈後面，原地只留一個跳到那裡的 Jump；離開的是 finally 區間或 catch 區塊時用 Leave，VM 會先執行經過的 finally。這段程式放在迴圈後面有兩個理由：Drop 若落在 try 的保護區間裡，之後到 catch 的例外邊就帶著沒有定義的迭代器，而 catch 之後迴圈還要繼續；PHP 也把釋放迴圈變數時丟出的例外算在迴圈結尾，迴圈裡的 catch 接不到（ZEND_FREE_ON_RETURN）。`return` 的小段落只釋放最內層、裡面還有 `foreach` 的那個帶 finally 的 `try` 之內的迴圈（沒有這種 `try` 就是全部迴圈），放在那個 `try` 裡，之後的 Return 再經過 finally，外面的迴圈在 frame 結束時釋放。從 `return` 到小段落的路上還要經過另一個 finally 時，PHP 先執行那個 finally 才釋放迴圈，而回傳值放在暫存器裡撐不過 finally（它的程式會重複使用暫存器），所以 Return 留在原地，回傳值由 VM 的待處理狀態持有，finally 之後 frame 結束時才釋放暫存器。沒有迭代器要釋放、也沒有離開 finally 或 catch 區塊的跳躍就是一般的 Jump。

### 執行

- **展開**：指令回傳可捕捉的錯誤時，從目前 frame 的 pc 找最內層的保護區間。有就進入它的處理區塊：丟掉這個 frame 還沒送出的引數與還沒完成的呼叫，釋放在處理區塊不再使用的暫存器（PHP 的 cleanup_live_vars），Catch 把例外放進暫存器，Finally 把它記成待處理。沒有就彈出 frame，在呼叫者的呼叫指令上繼續找。彈出 frame 時釋放區域變數所觸發的解構子若丟出例外，它成為目前的例外，原本的接在 previous。
- **巢狀執行**（解構子、magic method、`__toString`）沒有處理區塊接住時，例外以 Go 錯誤回到發起它的指令，在外層 frame 繼續展開。
- **未捕捉**：`{main}` 也沒有處理區塊時照 zend_exception_error 回報。使用者覆寫了 `__toString` 就呼叫它並以它的結果當訊息；它自己又丟出例外時，回報的是那個例外，trace 的第一格是 `[internal function]`。
- **沒有例外時不多做事**：try 區塊沒有進入指令，例外表只在丟出時查。函式有例外表時，進入 frame 多記一個整數（引數堆疊的深度）。
- **活性分析**把保護區間裡每條指令到處理區塊入口的邊算進去，所以活過 try 的暫存器不會在區間內被提早釋放，區間內的暫存器照舊在最後一次使用後釋放，解構子的時機不變。逐暫存器的分析（超大函式）也一樣。完全沒有活性資訊的函式（超過分析的工作量上限）不釋放，和之前相同；Throw 把例外移出暫存器、Return 把回傳值移出暫存器，所以這種函式裡例外與回傳值也只有一個持有者（`TestStage7CUnwindingLeavesNoHolderInRegisters`）。
- **手寫的 bytecode**：待處理狀態記著它屬於哪個 Finally，EndFinally 只接受自己那一個，否則以內部錯誤結束。驗證器原有的「一般控制不能進入處理區塊」「離開 Finally 區間要用 Leave」沒有放寬。

### 效能

量測用「Runtime layout benchmarks」工作流程，在 GitHub 的 ubuntu-24.04（amd64）runner 上以 benchstat 比較，原始輸出在 [stage7c](../implementation/evidence/W-17-vm/stage7c)。

- **沒有例外表的程式**：main（3bff802）與本分支（97c8c50，四次審查的修正都在內）各自建置的測試執行檔交替跑 10 輪 `BenchmarkVMDispatch`（[dispatch.benchstat.txt](../implementation/evidence/W-17-vm/stage7c/dispatch.benchstat.txt)）。`switch` 分派的五個工作量：算術 −3.6%、分支 −3.6%、字串串接 +1.5%，`fib` 與陣列量不出差異，全部十五格的幾何平均 −0.67%。每次執行多配置約 750 bytes，來自 frame 物件多出的欄位（frame 以 16 個為一塊配置）。
- **try 的成本**：同一個測試執行檔裡各 100,000 圈的迴圈，各跑 10 次（[try-cost.benchstat.txt](../implementation/evidence/W-17-vm/stage7c/try-cost.benchstat.txt)）。

| 工作量 | 每次執行 | 對照 |
|---|---|---|
| 一般迴圈 | 12.87 ms ± 3% | |
| 同一個迴圈放在 `try` 裡 | 12.87 ms ± 0% | 量不出差異 |
| 迴圈主體是 `try`／`catch` | 13.09 ms ± 0% | +1.7%，多的是 try 結尾的一個 Jump，PHP 也有 |
| 主體兩個陳述式的迴圈 | 16.80 ms ± 1% | 下一列的對照 |
| 主體是 `try`／`finally`，兩個陳述式各在一邊 | 20.49 ms ± 0% | +22%，每圈多 Leave 與 EndFinally 兩條指令，PHP 也多 FAST_CALL 與 FAST_RET |
| 呼叫一般函式 | 20.32 ms ± 1% | |
| 被呼叫的函式裡有 `try` | 21.69 ms ± 0% | +6.7%，函式有例外表時，返回前多一次暫存器掃描 |
| 每圈丟出並捕捉一個例外 | 188.9 ms ± 0% | 每次約 1.9 微秒、7 次配置 |

第一次量測時每個 try 都以 Leave 結束，Leave 又以 map 查目標的活性資訊，`try`／`catch` 的迴圈慢 12%、`try`／`finally` 慢 62%（[try-cost-before-fix.benchstat.txt](../implementation/evidence/W-17-vm/stage7c/try-cost-before-fix.benchstat.txt)，那一次的 `try`／`finally` 是和一般迴圈比）。改成沒有 finally 的 try 以 Jump 結束、活性資訊直接掛在處理區塊與 Leave 指令上，才降到上表的數字。上表與分派的數字都是四次審查的修正完成後在 97c8c50 上量的，迴圈後小段落的做法沒有讓這些工作量變慢。之後第五、六次審查的修正只動到 `foreach` 裡的 `return`、frame 結束時有例外的情況與 `exit`，沒有碰到這些工作量走的路徑。finally 進出的兩條指令各做一次暫存器掃描，還有縮短的空間，列在已知缺口。

### 順便修掉的差異

- `match` 沒有命中而主體是物件時，訊息是 `of type` 接類別名稱，原本寫成 `object`。
- `exit` 的引數是物件時是可以捕捉的 TypeError，原本以不支援結束。

### 獨立審查

agy 的 Opus 額度用完，Codex 在這台機器上沒有符合條件的模型，所以由內建的 Opus 在全新的脈絡進行，只拿到需求與程式碼。審查跑了 277 個 PHP 探測（arm64 映像，另有 47 個在 386）、把 28 個解構時機的探測塞進超大函式、以 209 個程式各 8 個 goroutine 檢查同一個 `Program` 的並行執行（`-race`）、手寫帶例外表的 bytecode，以及逐套件的 race 檢查。沒有 P0 或 P1。下面是相對 main 的回歸，都已修正並加上修正前會失敗的回歸測試，修正前的輸出在 [stage7c/red-review-fixes.txt](../implementation/evidence/W-17-vm/stage7c/red-review-fixes.txt)：

- **手寫 bytecode 能讓驗證器與 VM 對 EndFinally 的去向看法不同**（P2）。VM 從 EndFinally 所在的位置往外找下一個要執行的 finally，驗證器與活性分析原本從處理區塊的起點找。把一個 finally 的 EndFinally 放進另一個較晚開始的 finally 區間裡，驗證器就會接受讀取已經被第二個 finally 清掉的暫存器。現在三處用同一條規則：每個 EndFinally 接到哪些目標，照 VM 的走法在驗證開始時算好（`TestFormat19FollowsEndFinallyThroughALaterFinallyRange`）。審查建議直接拒絕這種擺法，但那會連 `finally` 裡再放 `try`／`finally` 的合法程式一起拒絕。
- **`new` 與類別名稱不在同一行時，例外記到 `new` 那一行**（P2）。PHP 的 AST 節點取第一個子節點的行，也就是類別名稱那一行。`throw` 的運算元換行時，`Can only throw objects` 也報在運算元那一行（`review7c_line_multiline_new`、`review7c_line_throw_multiline`、`review7c_throw_line_multi`）。
- **函式結束時才解構的物件，解構子裡建立的例外 trace 多一格**（P2）。PHP 在釋放區域變數前已經把目前的 frame 換成呼叫者（zend_leave_helper）。這在 main 上就不同，原本列在已知缺口，但只有未捕捉時看得到；例外可以捕捉之後，`getTrace()` 也看得到，所以一併修掉：正在釋放變數的 frame 標成「已離開」，backtrace 略過它，並以它下面那個 frame 當呼叫者。不搬動 frame 是因為 frame 物件與暫存器視窗依深度重用，先彈出再釋放會讓解構子的 frame 蓋到還沒釋放完的變數（五個 `review7c_dtor_*`）。
- **`return` 在 `foreach` 裡時，迭代器比區域變數晚釋放**（自己查到的，main 上就有）。有 finally 的函式由 VM 照 PHP 的順序釋放，沒有的函式卻相反。第一次的修法是讓編譯器在 Return 前釋放迭代器，第二次審查發現那會讓 `foreach` 裡 `try`／`catch` 內的 `return` 被驗證器拒絕，改成下面「第二次審查」的做法（`review7c_return_releases_iterator`）。
- **重新宣告內建例外的屬性時，型別不合的錯誤報錯的屬性**（P3）。PHP 依父類別的屬性順序檢查，原本依子類別的宣告順序（`fatal_review7c_prop_type_order`）。

審查指出、main 上就有的差異列在已知缺口：`switch` 主體的暫存值太早釋放、巢狀呼叫的引數在例外時的釋放順序、方法與函式呼叫跨行時引擎錯誤的行號、執行期才知道名稱的內建類別、重新宣告內建類別的時機。審查另外提出的省記憶體做法（例外表的索引只涵蓋有 handler 的那一段指令）還沒做，也列在已知缺口。

### 第二次審查

Codex 的審查用量在 PR 開出時已用完，依規則改由另一位獨立審查者檢查第一次審查之後的改動（修正、效能調整與合併 main），同樣是內建的 Opus、全新的脈絡、只拿到需求與程式碼：175 個探測在 arm64、61 個在 386，並和修正前的樹（ad3efef）與 main 各自對照，另有手寫 bytecode 與 157 個程式的並行執行檢查。找到一個 P1 與四個 P2，都已修正並加上修正前會失敗的回歸 fixture，修正前的輸出在 [stage7c/red-review2-fixes.txt](../implementation/evidence/W-17-vm/stage7c/red-review2-fixes.txt)：

- **`foreach` 裡 `try`／`catch` 內的 `return`，以及從巢狀 `foreach` 的 `try` 裡 `break 2`／`continue 2`，被驗證器拒絕**（P1）。釋放迭代器的 Drop 落在 try 的保護區間裡，之後的指令到 catch 的例外邊就帶著沒有定義的迭代器，而 catch 之後還要繼續走訪。`return` 的情況是第一次審查的修法造成的回歸，`break`／`continue` 的情況從一開始就有。這一輪先改成不放 Drop、交給 VM 依活性釋放，複查發現那又引進兩個回歸，最後的做法見下面「複查」（`review7c_r2_c01_ret_foreach_try_catch`、`review7c_r2_g02_break2_in_try_nested_foreach`、`review7c_r2_g09_switch_in_try_return`）。
- **frame 結束時的釋放順序**（P2）。例外往外傳時，PHP 先釋放還沒完成的呼叫與暫存值（cleanup_unfinished_calls、cleanup_live_vars），這時 frame 還是目前的 frame，然後才換成呼叫者並釋放變數。原本先釋放變數，而且第一次審查加的「已離開」標記讓暫存值的解構子在 backtrace 裡少了這個函式。現在順序是暫存器、還沒完成的呼叫、標成已離開、變數、多出的引數、`$this`、closure（`review7c_r2_a01_unwind_tmp_vs_cv`）。
- **略過已離開的 frame 時，連它的 `Closure::call`、`__invoke` 或 `__call` 那一格也丟了**（P2，第一次審查的修法造成）。這幾格是內部方法，還在執行中，照樣列出；由 `Closure::call` 或 magic method 的 closure 進入時，解構子那一格的呼叫者是內部函式（`review7c_r2_closure_call_dtor_trace`、`review7c_r2_closure_invoke_dtor_trace`）。
- **`throw` 與以運算式指定類別的 `new` 的行號只修對一部分**（P2）。PHP 用的是編完運算元之後的行（最後編譯的子節點），不是第一個子節點的行。`throw` 不再自己設行號，動態類別的 `new` 也沿用類別運算式結束的行（`review7c_r2_e07_throw_nonobj_coalesce`、`review7c_r2_e08_throw_call_multiline`、`review7c_r2_new_dynamic_class_line`）。
- **重新宣告內建例外的屬性時只檢查型別**（P2）。PHP 對每個屬性依序檢查 static、readonly、存取等級與型別，原本漏掉前三項或順序不對，`static $message` 甚至不報錯（四個 `fatal_review7c_r2_prop_*`）。

列入已知缺口的：常數陣列當 `throw` 運算元時的行號、已離開的 frame 的陣列與物件引數在 backtrace 顯示成 NULL、對物件做陣列寫入（main 上就有）。

### 複查

第二次審查的修正改到 frame 結束與迴圈跳出的路徑，所以請第三位審查者（同樣是全新的脈絡）只複查那一段改動：150 個探測在 arm64、20 個在 386、15 個在超大函式裡，並和修正前的樹（0f22146）對照。找到兩個由第二次修正引進的 P1，都已修正並加上回歸 fixture：

- **catch 區塊裡 `return`、`break N`、`continue N` 離開 `foreach` 時，迭代器在進入 catch 時就被釋放**（P1）。不放 Drop 之後，catch 這條路上沒有指令用到迭代器，活性分析判它在 catch 入口已經沒用。陣列和裡面的物件因此在 catch 的輸出之前就解構。
- **巢狀 `foreach` 裡 `return` 時，迭代器由外而內釋放**（P1）。frame 結束時依暫存器順序釋放，PHP 則在 RETURN 前由內而外。

兩者的根因相同：迭代器的釋放順序與時機要照 PHP，就得由編譯器明確寫出來，不能交給活性判斷。最後的做法是上面「編譯」那一段的迴圈後小段落，由內而外的 Drop 之後才是 Jump 或 Return。這也讓釋放迴圈變數時丟出的例外照 PHP 算在迴圈結尾，原本打算列缺口的那一項不必列了（`review7c_r3_catch_return_in_foreach`、`review7c_r3_continue2_in_catch`、`review7c_r3_break2_in_catch`、`review7c_r3_return_three_foreach_levels`、`review7c_r3_return_in_finally_in_foreach`、`fatal_review7c_r3_iterator_free_throws_at_loop_end`）。

複查指出、修正前就有的差異列在已知缺口：還沒完成的呼叫已經送出的引數在例外時的釋放時機、`Closure::call` 的引數存活時間、`exit` 時暫存值的釋放時機、`return` 經過 finally 時迭代器的釋放順序。

迴圈後小段落的做法是複查之後才寫的，所以再請第四位審查者只看這一段：554 個探測（其中 460 個由腳本排列各種迴圈、`try` 位置與跳出方式產生），並以 30,000 個變異過的 bytecode 檢查驗證器與 VM。這段改動本身沒有只在新版出現的差異，沒有程式被驗證器拒絕。它另外找到兩個之前就有的問題，都和解構子在釋放迭代器時丟出例外有關，已修正：

- **`try` 裡的 `foreach` 被例外中斷，迭代的物件解構時又丟出例外，結果沒有人接**（P1）。catch 用來放例外的暫存器和迭代器剛好是同一個編號，活性分析把它算成在 catch 入口還在用（catch 會讀它），於是迭代器沒有在進入 catch 前釋放，而是在放入例外時才被擠掉，那時丟出的例外已經算在 catch 區塊裡。現在 catch 暫存器的舊值和其他暫存值一起在進入處理區塊前釋放，第二個例外照 PHP 把第一個接在 previous，由同一個 try 接住（`review7c_r4_iterator_free_throws_into_catch`）。
- **`return` 在 `foreach` 裡、外面有 finally，釋放迭代器時丟出例外，finally 沒有執行，旁邊的 catch 也沒接到**（P1）。finally 在迴圈外面時，現在同樣走迴圈後的小段落：先釋放迭代器（例外算在迴圈結尾，try 的 catch 接得到），才執行會經過 finally 的 Return（`review7c_r4_return_iterator_free_throws_catch_finally`、`review7c_r4_return_iterator_free_throws_finally_only`）。finally 在迴圈裡面的情況仍是已知缺口。

審查另外指出小段落多出的跳躍可以再省（有小段落的迴圈正常結束時多一個 Jump），列在已知缺口。

### 第五次審查

上面兩項修正寫完之後，PR 開著時 Codex 仍回覆用量用完，所以合併前再請一位審查者只看這兩處：331 個探測（282 個由腳本產生），並和修正前的樹對照。兩項修正本身正確：它們針對的寫法，修正前錯 17 個，修正後全對。審查另外找到兩個之前就有的問題，已修正：

- **`foreach` 裡的 `try`／`finally` 內又有 `foreach`，在裡面 `return`**（P1）。原本這種 `return` 留在原地，內層的迭代器在進入 finally 時依暫存器順序釋放；釋放時解構子丟出例外的話，例外算在 finally 的入口，也就是 `try` 的保護區間之外，`try` 的 catch 與 finally 都被跳過，回傳值也沒被取代。現在 `return` 找出最內層、裡面還有 `foreach` 的那個帶 finally 的 `try`，把它裡面的迴圈交給迴圈後的小段落：由內而外釋放，小段落在那個 `try` 裡，例外照 PHP 由它的 catch 接住、finally 照樣執行，之後的 Return 再經過 finally。從 `return` 到小段落的路上如果還要經過另一個 finally，`return` 仍留在原地，因為 finally 的程式會重複使用暫存器，回傳值撐不過去（`review7c_r5_return_inner_foreach_in_try_finally`、`review7c_r5_return_iterator_throws_catch_finally`、`review7c_r5_return_iterator_throws_finally_returns`、`review7c_r5_return_iterator_throws_finally_runs`；後一種情況的回傳值由 `review7c_r5_return_through_inner_finally_keeps_value` 守住，修正途中的一版就把它回傳成 finally 裡的字串）。
- **函式返回時兩個變數的解構子都丟出例外，第二個例外被丟掉**（P2）。frame 結束時只留第一個錯誤。現在照 PHP 讓後一個例外成為目前的例外，前一個接在它的 previous。W-14 的執行框架遇到後一個 throw 取代前一個時本來就會接上，這種情況直接採用後一個，不重複接（`review7c_r5_two_local_destructors_throw`、`review7c_r5_two_iterator_destructors_throw`）。

前四次審查留下的約 1,500 個探測，對修正後的版本重跑：除了列在已知缺口或預期不支援的之外沒有不同，前四次審查找到、已修正的寫法也沒有再出現差異。

### 第六次審查

上面兩項修正再由一位審查者只看這一次的改動：800 個探測（518 個由腳本產生），和修正前的樹對照。兩項修正都正確：例外串接那一項，修正前 20 個探測錯 19 個，修正後只剩下面這一個。審查找到三個之前就有的問題：

- **`exit` 時解構子丟出例外，例外被丟掉，結束碼是 0**（P1）。PHP 8 的 `exit` 會逐一展開 frame，某個 frame 的值釋放時解構子丟出例外，這個例外就取代 `exit`：在呼叫者那裡丟出，catch 接得到、接住之後程式繼續；沒人接就是 Fatal error，結束碼 255，多個例外有 `Next` 段落。VM 原本把 `exit` 當成直接結束，展開時的例外被丟掉。main 上這種程式因為用了 `throw` 會在 `Compile` 被拒絕，這個分支卻會執行並給出錯的結果，所以修掉：`exit` 由 VM 自己逐一彈出這次執行的 frame（不執行 finally），彈出時的例外照一般的例外處理（`fatal_review7c_r6_exit_destructor_throws_uncaught`、`review7c_r6_exit_destructor_throws_caught`、`fatal_review7c_r6_exit_two_destructors_throw`）。
- **解構子重新丟出正在展開的那個例外**（P3），以及 **`return` 的運算式丟出例外時內層迭代器的釋放順序**（P3）：罕見的寫法，列在已知缺口。

六次審查留下的約 2,600 個探測，對最後的版本重跑：除了列在已知缺口、預期不支援，或審查者自己用了內建函式的探測之外，沒有不同。

測試程式加到 1,072 個（新增 145 個 `exception_*`、`throw_*`、`try_*`、`finally_*`、`catch_engine_*` 與對應的 `fatal_*`，以及審查的 42 個回歸 fixture），三個 profile 各 3,216 項全部和 PHP 8.5.12 逐位元組相同。

## 階段八

第八階段分兩部分。第一部分修掉七 C 留下的展開順序缺口，第二部分加入 generator、`yield` 與 Traversable。兩部分都需要新的 bytecode，格式升到 1.10，規則在 [W-16 文件](W-16-bytecode.md)的「格式 1.10」。1.0 到 1.9 的檔案照樣能載入，舊版檔案裡出現 1.10 的表格、旗標、指令或 Aux 時以 `ErrInvalid` 拒絕，訊息指出需要 1.10。

### 展開的順序

七 C 的 VM 在展開時依暫存器編號釋放值，PHP 則依編譯器算出的 live range（zend_calc_live_ranges）。暫存器是照堆疊方式配置的，大部分情況兩者剛好一致，不一致的有三種：

- **還沒完成的呼叫**：PHP 先釋放還沒完成的呼叫（cleanup_unfinished_calls），由最內層開始，每個呼叫依序釋放引數、物件、多出來的具名引數與 closure；之後才釋放其他暫存值（cleanup_live_vars）。`g(new D(1), g(new D(2), t()))` 在 `t()` 丟出例外時，PHP 先解構 D(2)。
- **`return` 釋放過的迴圈變數**：`return` 在原地依序釋放迭代器（ZEND_FREE_ON_RETURN），迴圈變數的 live range 從那裡切開，重新開始。所以 `return` 之後的程式（例如 catch 再丟出）展開時，內層迭代器排在外層前面；`return` 的運算式本身丟出例外時，則是外層在前。
- **exit 與 throw 留下的暫存值**：VM 的活性分析會在「之後的路徑都不再使用」的地方釋放暫存器。`$x = [new D(1), exit("bye")]` 的陣列，在 exit 那條路徑上已經不會再用到，所以 exit 之前就被釋放了。PHP 是依程式碼的順序，只要後面還有用到，這個值就一直活著，exit 印出訊息後的展開才釋放它。

修法是讓編譯器輸出 VM 自己推不出來的資訊，其餘由 VM 推算，不逐項補特例：

- **展開表**（格式 1.10 的 Unwinds）記下每個呼叫還沒完成的範圍：引數放在暫存器的呼叫，逐一記下引數暫存器（UnwindCall）；用 InitCall、InitMethod、InitStatic、New 開始、引數放在引數堆疊的呼叫，只記範圍（UnwindPendingCall）。範圍之間只能巢狀或分開，所以「最內層還沒完成的呼叫」就是最後開始的那一個。表裡也記下每個釋放迴圈變數的 `return`（UnwindSplit）。
- **VM 依程式碼順序算 live range**（`vmLinearRanges`，演算法和 zend_calc_live_ranges 相同），只在函式第一次被展開時計算，結果以 `sync.Once` 存在共用的函式上。exit、throw 與 match 沒有比中時，它們位置上的 live range 所持有的暫存器，在活性分析裡算成被使用，所以不會先被釋放。
- **展開時的順序**（`releaseUnwound`）：先釋放失敗的那條指令的運算元（PHP 的 FREE_OP 在 HANDLE_EXCEPTION 之前），接著依展開表由內而外釋放還沒完成的呼叫，再依 live range 的起點釋放暫存值，最後才是其他還有值的暫存器。沒有活性資訊的函式在處理區塊入口仍然不釋放暫存器，和七 C 相同。
- **已送出的引數跟著 frame 走**：每個 frame 都記下進入時引數堆疊的深度，frame 被展開時釋放它自己送出、還沒被呼叫取走的引數。七 C 只有帶例外表的函式會記，其他 frame 的引數要等到處理區塊進入或執行結束才釋放。

`return` 經過 finally 時，PHP 依巢狀順序穿插「釋放迭代器」與「執行 finally」，回傳值放在暫存器裡等待（FAST_CALL 不會動到它）。Phego 的 finally 會重複使用暫存器，所以格式 1.10 讓 Leave 可以帶一個值（LeaveCarry）：Leave 執行 finally 時，值放在 finally 暫停的完成狀態裡，到目標時再寫回暫存器。`return` 編成一串小段落：每一段放在兩個 finally 之間最外層迴圈的後面，先釋放這一段的迭代器，再用帶值的 Leave 前往下一段，最後一段 Return。所以解構子在釋放迭代器時丟出的例外，會被包住那個迴圈的 try 接到。finally 改以其他方式結束時（自己 return、丟出例外、另一個跳躍），帶著的值當下釋放，和 PHP 釋放未完成的 RETURN 一樣。

其他三項：

- **`switch` 的主體**：暫存值當成 `switch` 自己的迴圈變數，留到最後一個 case 區塊之後的 Drop。`break` 經過 finally 之後才到這裡，`return` 與外層的 `break` 則和迭代器一樣先釋放它。釋放的行號是最後一個陳述式的行，和 PHP 的 FREE 相同。
- **解構子重新丟出正在展開的例外**：例外丟出、frame 釋放值的期間，每個解構子丟出的例外會立刻成為目前的例外，前一個接在 previous（`keepError`）。七 C 是先把同一個 frame 的錯誤兩兩接好，最後才接上正在丟出的例外，所以解構子丟出 `$e` 本身時，zend_exception_set_previous 的「已經在鏈裡」判斷看不到。

### Generator

照 PHP 的 GENERATOR_CREATE：generator 函式的呼叫照常接收並檢查參數，接著執行 GeneratorCreate。這條指令把 frame 從共用的值、位置與元素堆疊搬進 generator 自己的儲存（暫存器與區域變數一塊，位置與元素各一塊），呼叫的結果是 `Generator` 物件。恢復執行時，這個 frame 的指標被放到 frame 堆疊上，當成一次巢狀執行的最底層；`yield` 把它再拿下來，停在那條指令上。暫停的 frame 不在共用堆疊裡，所以之後的呼叫重複使用那些位置時，它持有的值不受影響（`TestVMGeneratorFrameOutsideStacks`）。元素位置的驗證規則只允許固定的幾種指令出現在 FetchDim 之後的直線序列裡，`yield` 不在其中，所以暫停時不會有指向陣列元素的位置留在 frame 上。

- **方法**照 zend_generators.c：`current`、`key`、`valid`、`next` 先跑到第一個 `yield`（ensure_initialized）；`send` 把值放進目前的 `yield` 再恢復；`throw` 把例外丟進暫停的位置，就像那個 `yield` 丟出的一樣，已經結束的 generator 則在呼叫者丟出；`rewind` 在已經前進之後丟出 Exception；`getReturn` 在還沒 return 時丟出 Exception；執行中又被恢復時丟出 `Cannot resume an already running generator`。`new Generator` 與 `clone` 照 PHP 拒絕。從方法恢復時，backtrace 在 generator 的 frame 下方顯示 `[internal function]` 與那個方法的 frame。
- **`yield`** 先算 key 再算值（zend_compile_yield）。自動遞增的 key 從 -1 起算，取用過的最大整數 key 加一。`yield` 讀過、之後不再使用的暫存器在暫停前釋放，所以 generator 持有的是唯一的一份。傳參照的 generator 對變數、元素與屬性產生參照，其他值照 PHP 發出 notice 後傳值。
- **`yield from`**：陣列與 Traversable 由之後的每次恢復逐一取值；另一個 generator 則成為委派的對象。PHP 用一棵樹加上 root 與 leaf 的快取表示委派，Phego 只讓每個 generator 記下它委派的對象，需要時沿著這條鏈找到最內層還沒結束的那一個。對象結束時，它的回傳值成為 `yield from` 的值；對象因例外而結束時，例外丟進委派它的 generator；同一個對象被另一個 generator 委派、而它已經中止時，丟出 ClosedGeneratorException。委派對象執行時，委派它的那些 generator 的 frame 也放在堆疊上（不執行），所以 backtrace 會列出整條鏈，和 PHP 的 placeholder frame 相同。
- **丟棄**：`Generator` 類別的解構子照 zend_generator_dtor_storage 處理。暫停的位置在帶 finally 的 try 裡時，先釋放 finally 不再使用的暫存值，再以「關閉」這種待處理狀態（pendClose）從那個 finally 恢復執行；EndFinally 遇到它就前往外層的下一個 finally，最後結束 generator。這時的 `yield` 丟出 `Cannot yield from finally in a force-closed generator`。沒有 finally 時直接釋放區域變數、`$this`、多出來的引數，最後是暫存值，和 zend_generator_close 的順序相同。
- **持有者與循環回收**：generator 的 frame、它 yield 的值與 key、回傳值、`yield from` 的來源與委派對象，都列在循環回收的圖上（`generatorEdges`）。generator 持有自己（`$g->send($g)`）時，要等回收才釋放。請求結束時還暫停的 generator，在一般的物件釋放順序裡執行它們的 finally。
- **資料歸屬**：`Generator`、`Traversable`、`Iterator`、`IteratorAggregate` 的類別描述唯讀、跨請求共用。generator 物件、暫停的 frame、送入的值、委派關係與走訪 Traversable 的狀態都屬於當次執行（`TestVMGeneratorsSharedProgram`，16 個 goroutine，`-race`）。

### Traversable 與迭代介面

`foreach`、`yield from` 與 `f(...$x)` 遇到 Traversable 物件時，Generator 用它自己的走訪函式，其他 Iterator 呼叫它的方法；IteratorAggregate 先呼叫 `getIterator`，直到拿到 Iterator 為止，拿到的不是 Traversable 時丟出 PHP 的 Exception。呼叫順序和 PHP 相同：`foreach` 在開始時 rewind 並檢查 valid，之後每一輪先 next、valid，再 current，迴圈要 key 時呼叫 key，最後才指定變數。`yield from` 每次取值都檢查 valid；展開引數則是每輪 valid、current、key，送出之後才 next。走訪 Traversable 的迴圈暫存器持有 Iterator，並以負的整數欄位指到 `vmState.objIters` 裡的狀態，記著 PHP 的 index 與已經讀出、還沒交給 IterKey 的 key。

類別連結照 zend_inheritance.c 與 zend_interfaces.c：Iterator 與 IteratorAggregate 的方法帶有 tentative return type，子類別的回傳型別沒寫或不相容時，在那個方法的行發出 Deprecated，帶 `#[\ReturnTypeWillChange]` 的方法除外。這是 VM 唯一認得的方法屬性，格式 1.10 以 MemberReturnTypeWillChange 傳給 VM，其他屬性仍在 `Compile` 拒絕。缺少的方法依介面宣告的順序列出；只實作 Traversable 的類別是 `in Unknown on line 0` 的 fatal，同時實作兩個介面也是 fatal。

### 效能

量測用「Runtime layout benchmarks」工作流程（run 46131128471，commit c9c0c7b），在 GitHub 的 ubuntu-24.04（amd64，Intel Xeon 6975P-C）runner 上以 benchstat 比較，每組 10 輪交替執行，原始輸出在 [benchstat/stage8](../implementation/evidence/W-17-vm/benchstat/stage8)。

- **沒有用到 generator 的程式**（vm-stage8，main 的 `100cfbb` 對 c9c0c7b）：VMDispatch、VMFrames、VMLocals 與 ExecutionCall 的時間幾何平均快 4.98%，遞迴的 fib 快 16%。沒有逐項量測是哪個改動造成的，可能和 `pop` 改成只釋放有值的暫存器、再一次清空有關，這只是推測。變慢的項目：closures 那組候選分派方式慢 0.3%～0.6%，ExecutionCall（W-14 的路徑，不經過 VM 的迴圈）慢 0.75%，每次執行的配置多 1%～1.3%，原因還沒有查。
- **generator 的 frame 布局**（generator-layout，同一個測試執行檔）：暫存器與區域變數合成一塊配置，比分開配置在建立 generator 時快 3.39%，每個 generator 少一次配置；foreach 走訪時差 0.27%。所以採用合成一塊的布局，分開配置的版本只留給量測用（`vmGenSplitStorage`）。每次恢復都是把 frame 的指標直接放回堆疊，值不在共用堆疊和 generator 之間來回複製，所以沒有拿「每次恢復都把值複製進出」的布局來比：那種布局每個元素多兩次複製，只會更慢。
- **foreach 走訪 generator** 每個元素約 342ns（2,000 個元素 684µs），比走訪陣列慢很多，列為已知缺口。

### 獨立審查

一位審查者只拿到需求和程式碼，用映像跑了約 45 個 PHP 探測（Part 1 的五項、Generator 的方法與錯誤、key、`send`、`yield from` 的共用與中止、`throw()` 穿過委派、force close、傳參照的 generator、stack trace、tentative return type、展開 Traversable、`$this` 的循環、請求結束的清理順序）。找到並修掉的問題：

- **P0**：`yield` 出現在方法、動態呼叫、`new`、具名或展開引數的呼叫裡時，暫停沒有把那個呼叫的紀錄和已送出的引數存起來。恢復時找不到呼叫，以不支援結束；恢復之前別的 frame 返回就釋放了那些引數；丟棄 generator 時 Go 直接 panic。現在暫停時把它們搬進 generator，恢復時放回去，關閉時在區域變數之後由內而外釋放（zend_generator_cleanup_unfinished_execution）。修正前的輸出在 [stage8/review-before-fix](../implementation/evidence/W-17-vm/stage8/review-before-fix)，回歸 fixture 是 `yield_in_*_args`、`generator_discard_in_call_args`、`generator_throw_in_call_args` 與 `generator_cycle_in_call_args`。
- **P3**：驗證器只檢查 GeneratorCreate 恰好一條、不在 handler 裡。現在也拒絕在它之前的 yield、繞過它或跳回它的邊與 handler，以及引數還沒送完時的建立。
- 審查回報的 P1（引數堆疊不是空的時候執行 Yield）在 P0 修好後是合法的 bytecode，VM 會保存那些呼叫。

另外，三個 profile 對照時找到 32 位元的自動遞增 key 在 PHP_INT_MAX 之後沒有回繞，一起修掉。

#### 第二次審查

第二位審查者檢查上面的修正，跑了 18 個探測（含 386 映像上的 key 回繞）。找到一個 P2：generator 停在巢狀的位置引數呼叫裡（`f(new D(1), f(new D(2), yield 1))`）時被丟棄，引數照暫存器的編號釋放，外層呼叫的先放；PHP 先放內層。`throw()` 與 finally 的路徑原本就對，因為它們走展開的釋放順序。現在關閉 generator 時，先釋放區域變數、`$this` 與多出來的引數，再把 frame 和它的呼叫放回堆疊，用同一套展開順序釋放。修正前的輸出在 [stage8/review2-before-fix](../implementation/evidence/W-17-vm/stage8/review2-before-fix)，回歸 fixture 是 `generator_*_nested_call_args` 與 `generator_destroy_mixed_call_args`。審查者列為待查的一項也一起補上：驗證器拒絕在建立 generator 之前就 return 的 generator 函式。

#### 第三次審查

PR 上的 Codex 審查回報用量已經用完，依專案規則改由第三位獨立審查者把關。它檢查第二次審查後的修正，也比對這個分支和 main 在沒有 generator 的程式上的差別，跑了 68 個探測。沒有相對 main 的回歸：沒有 generator 的 22 個探測全部和 PHP 相同，其中 4 個 main 是錯的。找到兩個分支內的問題：

- **P1**：丟棄停在 try／finally 裡的 generator 時，若釋放未完成呼叫的引數或暫存值時解構子丟出例外，finally 會被跳過。現在例外先暫存，finally 照常執行，結束後丟回這個例外；finally 自己丟出例外時，原本的例外接到它的 previous（zend_generator_dtor_storage）。
- **P2**：第二次審查的修正帶進來的退步。釋放這些值時 generator 的 frame 在堆疊上，解構子的 backtrace 多出 generator 與恢復它的方法那兩格。現在 frame 標成已離開，解構子的呼叫者是下面那個 frame，和 PHP 在呼叫者的 context 裡釋放相同。

修正前的輸出在 [stage8/review3-before-fix](../implementation/evidence/W-17-vm/stage8/review3-before-fix)，回歸 fixture 是 `generator_destroy_dtor_*` 與 `fatal_generator_destroy_dtor_throw_finally`。審查者沒有測到的一項：達到門檻時自動啟動的循環回收（沒有內建函式能觸發，也是既有的已知缺口）。

修正後三個 profile 各有 1,190 個程式，每個 profile 3,570 個對照全部相同。

## 階段八 B

`foreach`、`IterInit` 與 `Generator` 的方法恢復 generator 時，不再為每次恢復開一次巢狀執行。generator 的 frame 直接放到目前 frame 堆疊上、指令所在的 frame 上面，由同一個指令迴圈執行。這個 frame `yield`、`return`，或被例外、exit、停止（fatal、步數上限、取消）帶離時，迴圈把它拿下來，接著做這次恢復的下一步：委派時換下一個 generator 的 frame，否則回到發出恢復的那條指令，從它停下的地方做完（`genFinish`，不再計一步）。bytecode 格式不變，仍是 1.10。

從 Go 發出的恢復仍用巢狀執行：解構子丟棄 generator（`destroyGenerator`）、委派對象中止時立刻丟進例外（`genCurrentAfter`）、展開引數 `f(...$g)`，以及 `yield from` 一個 `getIterator` 回傳 generator 的 IteratorAggregate。這些路徑不在每個元素的熱路徑上。兩種恢復共用同一個步驟函式（`genResumeNext`，照 zend_generator_resume 的迴圈），差別只在 frame 由誰執行。

### 指令迴圈裡的恢復

- **紀錄**：發出恢復的指令有一筆紀錄（`vmResume`），從第一次恢復放進執行自己的恢復堆疊，直到指令做完才拿掉。指令做完前可能還要再恢復一次（`next()` 對還沒開始的 generator 會先跑到第一個 `yield` 再前進一次），期間 PHP 程式造成的其他恢復都疊在它上面。紀錄依深度重複使用，和 frame 物件一樣，不是每次恢復配置。
- **持有者**：方法呼叫與 `IterInit` 的紀錄持有 Generator 物件一份，和巢狀執行時指令持有的那份相同，成功、同步失敗、frame 離開後才失敗與停止這四條路徑都在同一個函式釋放（`genResumeFailed`）。`IterNext` 不再另外持有：它的迭代器暫存器在整個 fetch 期間都持有 generator，generator 執行的程式碰不到這個暫存器。PHP 的 FE_FETCH 也不增加參照計數。
- **離開 frame 的四種方式**：`yield` 與 `return` 在迴圈裡處理。例外在 `throwObject`、exit 在 `exitFrames` 處理，委派對象的例外照 PHP 丟進委派它的 generator，再沒有對象就從發出恢復的指令繼續展開。停止時 `popLeaving` 認得這種 frame（`genLeaveStopped`），照巢狀執行時的順序不釋放值。四條路徑都不遞迴：例外一路丟進一長串委派者時，`throwObject` 在同一個迴圈裡換下一個。
- **計數與上限**：frame 數上限與巢狀深度照舊在每次放上 frame 前檢查。PHP 的 zend_generator_resume 在 C 堆疊上呼叫執行器，所以 12,000 層巢狀恢復時丟出的 `Maximum call stack size` 和以前相同，只是不再用掉 Go 堆疊。
- **frame 的儲存**：恢復的 frame 直接在 generator 自己的儲存上執行，暫存器與區域變數都不搬。另一個做法是每次恢復把值複製到共用的值堆疊、離開時再複製回去，`yield` 時搬回。兩者放在同一個測試執行檔裡量（下面效能一節的 generator-frames），複製的版本在三個工作量都比較慢，所以量完就從正式程式碼移除，程式碼留在 commit `f141267`。
- **指令迴圈保持原樣**：迴圈和 main 只差 `Yield` 結尾的一個分支，只有 generator 的 frame 會走到。恢復的處理都在不 inline 的函式裡（`genYielded`、`genReturned`、`genFinish`）。發出恢復的指令和恢復後的 `return` 照 main 的寫法回傳錯誤，交給迴圈原本的 `raise`，`raise` 認得 `vmResumedError` 這種「frame 換了」的訊號，從新的頂層 frame 繼續。恢復的 frame 返回時由 `ret` 檢查，迴圈不檢查。第一版把這些放在迴圈裡，沒有用到 generator 的 VMDispatch 在 CI 上慢了 2% 到 10%，因為迴圈多了變數、標籤和 completion，編譯出的分派變差。`pop` 也不為每次返回檢查這種 frame，只有請求結束的展開、巢狀執行的清理與 `genPop` 會遇到它（`popLeaving`）。
- **沒有委派的 generator 走捷徑**：generator 沒有 `yield from` 別的 generator、沒有在執行、也沒有 do-init 旗標時，`genResumeNext` 的第一步只會選中它自己，所以不經過 `genCur` 就選它（`genPlain`），從 Go 發出的恢復也走這條路。這種 generator 為 `next`、`send`、`throw` 而 `yield` 時，恢復已經結束，`genMethodYielded` 直接算出結果、做完呼叫，不再經過 `genLeft`、`genFinish`、`genCallResumed` 與 `genMethodResult`。省掉的步驟只讀這種 generator 不會有的狀態，條件不成立時照通用的路徑。
- **委派的下一個值**：照 zend_generator_resume，`yield from` 陣列或 Iterator 時，下一個值在 generator 的 frame 放上堆疊之後才取。Iterator 的方法因此在 backtrace 裡看得到 generator，它們丟出的例外丟進 generator 停住的 `yield from`，exit 則關閉 generator（`genFetchDelegated`）。

### 順便修掉的差異

撰寫邊界測試時，新的 fixture 在 main 上找到兩處和 PHP 不同，修正前的輸出在 [stage8b/main-before-fix](../implementation/evidence/W-17-vm/stage8b/main-before-fix)：

- **委派對象裡的 exit**：PHP 把 unwind_exit 丟進每一個委派者（zend_generator_resume），委派者不執行 finally 就關閉。Phego 原本只關閉最內層，外層要到請求結束才被丟棄，這時會執行它的 finally（`generator_resume_exit_delegate`）。現在 exit 依序關閉委派鏈（`vmGenerator.exitIn`）。
- **方法自己丟出的錯誤沒有方法那一格**：`rewind()`、`getReturn()` 與恢復執行中的 generator 時的錯誤，PHP 的 trace 第一格是 `Generator->rewind()` 等方法，Phego 少了這一格（`generator_resume_method_errors`、`generator_resume_methods`）。

### 獨立審查

dispatch 的外部審查層級在這台機器上用不了（agy 額度用完、Codex 沒有可用的模型），所以由內建的 Opus 在全新的 context 裡審查，只拿到需求與程式碼。審查者寫了 42 個 PHP 探測，和固定映像比對。另外 15 個探測做了每個步數上限與每次輸出後取消的掃描，分支和 main 逐行相同（有活性資訊 4,205 行、沒有 4,124 行）。在 32 MB 的 Go 堆疊上限下，跑了 20,000 層的 `yield from` 丟出例外與 exit，和 11,000 層的 foreach 鏈。沒有找到相對 main 的退步。找到的問題：

- **P1（main 就有）**：`yield from` 一個 Iterator 時，它的 `next()`、`valid()`、`current()` 或 `key()` 丟出的例外，PHP 丟進 generator，由 generator 的 catch 接住。Phego 讓恢復失敗，例外跳過 generator 的 catch 與 finally，到了呼叫端。原因是下一個值在 generator 的 frame 放上堆疊之前就取了。修法見上面「委派的下一個值」。回歸 fixture 是 `yield_from_iterator_throws`，修正前的輸出在 [stage8b/review-before-fix](../implementation/evidence/W-17-vm/stage8b/review-before-fix)。
- **P3**：迴圈、`throwObject` 與 `exitFrames` 的 Go frame 因為新的 completion 變數變大，每個巢狀執行都要付。現在改由小函式持有，迴圈的區域變數是 0x848 bytes，比 main 的 0x860 小。
- **P3**：量測用的複製候選留在正式程式碼裡。量完已移除。
- 待查的一項：`genRelease` 不檢查拿掉的是不是最內層的紀錄。現在會檢查，不符時 panic，由執行的 recover 轉成內部錯誤，不會拿掉別的指令的紀錄。

main 就有、列進已知缺口的：12,000 層的巢狀恢復上限、exit 被解構子的例外取代後結束碼遺失、沒有活性資訊時和 PHP 不同的輸出。

第一次審查之後，為了效能又改了五個 commit（`12298cd` 到 `2d6187d`），所以由另一位審查者只檢查這一段。agy 的 Opus 額度用完，Codex 沒有符合條件的模型，同樣由內建的 Opus 在全新的 context 裡審查。它寫了 32 個新的 PHP 探測，涵蓋 send、throw、next 途中解構子重入同一個 generator、結果暫存器的解構子丟出例外或 exit、send 進同時被別人 `yield from` 的 generator、恢復執行中的 generator、finally 裡的 `yield`。這些探測加上第一次審查的 45 個，在 `ed595e2` 與 `2d6187d` 上的輸出、結束狀態與步數逐位元組相同。每個步數上限與每次輸出後取消的掃描也相同（7,188 行，另兩組 9,490 行與 978 行）。在 2 MB 的 Go 堆疊上限下，20,000 層的 `yield from` 與 8,000 層的 foreach 遞迴都跑完。

這段沒有找到退步。它提出兩個成本為零的改法，都採用了：沒有委派的捷徑放進 `genResumeNext`，讓從 Go 發出的恢復也用得到。`genLeft` 與 `genYielded` 判斷「generator 自己 yield 了值」的條件抽成同一個函式（`genYieldedOwn`）。改完（`4b59781`）重跑同一組探測與三組掃描，結果和 `ed595e2` 逐位元組相同。它和 PHP 比對時另外找到三個 main 就有的差異，列進已知缺口。探測與掃描的輸出在 [stage8b/review2](../implementation/evidence/W-17-vm/stage8b/review2)。

### 資料大小

第八階段讓 VM 每次執行多配置 128 bytes。原因是 `vmState` 從 1,144 bytes 長到 1,232 bytes，Go 把這次配置從 1,152 bytes 的大小級距放進 1,280 bytes 的級距。配置次數沒變。frame 區塊一次配置 16 個 frame，每個 frame 多 8 bytes 後仍在同一個級距，所以不是原因。現在 `vmState` 的旗標排在一起，generator 與走訪 Traversable 的狀態移到第一次用到才配置的 `vmGenRun`，回到 1,144 bytes。`vmFrame` 回到 272 bytes，`vmGenerator` 維持在 416 bytes 的級距。量測方式與兩個 commit 的大小在 [stage8b/stage8-costs](../implementation/evidence/W-17-vm/stage8b/stage8-costs)。

第八階段量到 ExecutionCall 慢 0.75%。這條路徑（W-14 的 `call`、`callInScope`、`invoke`、`local`、`check`、`heap.unset` 與測試本身的 closure）在 `100cfbb` 與 `b1372a1` 編出的 linux/amd64 機器碼逐條相同，只有測試準備階段兩條 LEAQ 的運算元印法不同。變的是函式的位置：`callInScope` 從 64 bytes 對齊後的第 32 byte 移到第 0 byte，`invoke`、`local` 與 `run` 則從第 0 byte 移到第 32 byte。所以這 0.75% 來自程式碼在執行檔裡的位置，不是這條路徑上的改動，沒有可以修的程式碼。比對的指令與結果在同一個證據目錄。

### 效能

量法：「Runtime layout benchmarks」workflow 的 vm-stage8b 工作用 `tools/benchstat-pair.sh`，在同一台 GitHub runner 上交替跑 main（`b1372a1`）與分支各 10 輪。新加的 benchmark 以額外檔案疊到 main 的樹上，兩邊跑的是同一份 PHP 檔。每個元素的時間是每次執行的時間除以 2,000。PHP 的對照由 generators-vs-php 工作在另一台 runner 上做：固定映像裡的 PHP 8.5.12 以 `php -n` 執行 `tools/php-vmbench.php`，跑同樣的檔案、同樣 2,000 個元素，輸出 Go benchmark 的格式，再和同一台 runner 上的 Phego 一起交給 benchstat（`-ignore goos,goarch,pkg,cpu`）。每一輪的原始輸出與 runner 的 CPU 都在 [benchstat/stage8b](../implementation/evidence/W-17-vm/benchstat/stage8b)。

效能的最後一版 `2d6187d` 跑了兩輪，分到兩種 CPU。之後的 `4b59781` 只把捷徑搬進 `genResumeNext`，指令迴圈裡的恢復多一次函式呼叫，其他步驟相同，沒有另外量。每個元素的時間（main → `2d6187d`）：

| 工作量 | AMD EPYC 7763 | AMD EPYC 9V45 |
|---|---|---|
| foreach 走訪 generator | 499 → 465 ns（−6.9%） | 265 → 223 ns（−15.7%） |
| `yield from` 兩層 | 538 → 491 ns（−8.8%） | 270 → 236 ns（−12.7%） |
| `send` 迴圈 | 845 → 820 ns（−2.9%） | 456 → 487 ns（+6.8%） |

沒有用到 generator 的 benchmark：7763 上 VMDispatch 與 VMFrames 的 arith、branch、fib 慢 1.7%～3.1%，走訪陣列（VMGenerators/array）慢 9.0%。9V45 上 fib 快 6%～8%，arith、branch 慢 1.5%～2.7%，走訪陣列沒有差別。ExecutionCall 兩輪都沒有差別。

這些起伏大多來自程式碼在執行檔裡的位置。`2d6187d` 只改了 `vm_generator.go` 裡 generator 專用的函式，上面這些 benchmark 走的指令迴圈與函式，和前一個 commit `9768709` 的原始碼完全相同。同一型 CPU 上兩次的結果卻不一樣：7763 上 `9768709` 的 arith 快 2.6%、fib 快 2.7%，`2d6187d` 變成慢 2.8%、慢 1.9%。9V45 上 `9768709` 的 fib 沒有差別，`2d6187d` 快 8%。原因和第八階段 ExecutionCall 的 0.75% 相同，函式移動位置就足以造成 5% 以上的差距。Go 沒有固定函式位置的選項，CI 也就量不出比這更小的差別。

send 迴圈的結果也隨 commit 與 CPU 來回變動：

| commit | runner 的 CPU | send 和 main 比 |
|---|---|---|
| `12298cd` | EPYC 7763 | +11.6% |
| `6166569` | EPYC 9V74 | −1.5% |
| `a4d1f25`（兩輪） | Xeon 6975P | +4.9%、+4.6% |
| `9768709` | EPYC 7763／EPYC 9V45 | +14.3%／沒有差別 |
| `2d6187d` | EPYC 7763／EPYC 9V45 | −2.9%／+6.8% |

每一版確實少做的工作，用本機的 Linux 容器模擬 amd64 來比：main 與分支輪流各跑 8 輪，取最小值，send 的差距從 `9768709` 的 +6% 縮到 `2d6187d` 的約 +1%。模擬的時間只用來比較同一台機器上兩版的工作量，不當成效能數字。

和 PHP 比，Phego 仍然慢很多。generators-vs-php 第一輪的每個元素時間：

| 工作量 | amd64（Xeon 6975P）Phego／PHP | arm64 Phego／PHP |
|---|---|---|
| foreach 走訪 generator | 260 ／ 23.7 ns | 491 ／ 36.7 ns |
| `yield from` 兩層 | 276 ／ 27.9 ns | 508 ／ 39.8 ns |
| `send` 迴圈 | 467 ／ 23.8 ns | 853 ／ 39.4 ns |
| 走訪陣列（沒有 generator） | 426 ／ 13.3 ns | 719 ／ 21.0 ns |

「不比 PHP 慢」的目標這個階段沒有達到。在 arm64 的 Linux 容器裡對 foreach 做的 profile（[profile-foreach](../implementation/evidence/W-17-vm/benchstat/stage8b/profile-foreach)，只看比例）：指令迴圈與值的操作約占 65%，恢復本身約 13%，取值與 key 約 12%，`yield` 約 4%。連沒有任何恢復的陣列走訪都比 PHP 慢約 32 倍，所以剩下的差距主要是每條指令的分派、參照計數與暫存器釋放，要在整個 VM 處理，恢復機制再省也追不上。

## 階段九

第八階段 B 量到連沒有 generator 的陣列走訪都比 PHP 慢約 32 倍，差距在指令迴圈與值的操作。這個階段先建立固定的量測，再依 profile 的大小處理。bytecode 格式不變，仍是 1.10。對應 REQ-001、REQ-025、REQ-026，T-029～T-032 維持 `not_run`。

目標是每個工作量在 amd64 與 arm64 的 runner 上都不超過 PHP 8.5.12 的 3 倍。這一批四項改動做完，11 個工作量沒有一個達到，比值從 11～51 倍降到 6～37 倍。剩下的成本與需要的後續工作列在本節最後。

### 量測

- **工作量**：`internal/runtime/testdata/vmbench/workloads.json` 列出 11 個 PHP 程式與一個空程式，涵蓋整數運算、浮點運算、字串串接、整數鍵與字串鍵的陣列讀寫、`foreach`、函式呼叫、遞迴、方法與屬性、closure、generator。每個程式定義 `run()`，回傳一個整數，清單記下 PHP 8.5.12 回傳的值，兩邊執行前都先核對。
- **Phego**：`BenchmarkVMWorkloads`，一次操作是一次完整的 `Run`。
- **PHP**：`tools/vmbench-vs-php.sh` 在同一台機器上交替執行 Phego 與固定映像裡的 PHP，各 10 輪。PHP 在同一個行程裡重複呼叫 `run()`，所以不含啟動時間。`tools/vmbench_table.py` 取每一邊的中位數，先扣掉空程式的時間，再除以元素數，得到每個元素的時間與比值。
- **PHP 的兩種設定**：比值對照的是 `php -n`，也就是關閉 OPcache 的 Zend 直譯器。同一個執行檔開啟 OPcache 與 tracing JIT 的時間列在另一欄當參考，產品目標最後要比的是它。
- **前後對照**：「Runtime layout benchmarks」workflow 的 stage9-pair 工作用 `tools/benchstat-pair.sh`，把改動前後的兩個 commit 各自編成測試執行檔，在 amd64 與 arm64 的 runner 上交替執行 10 輪，每一輪先跑的一邊輪流換。每一項改動各量一次。
- **限制**：Phego 以預設的 GOMAXPROCS 執行，Go 的垃圾回收可以用到其他核心，PHP 只有一條執行緒，會配置記憶體的工作量對 Phego 有利。benchstat 的原始輸出沒有扣掉空程式，比值以表格為準。

原始輸出在 [benchstat/stage9](../implementation/evidence/W-17-vm/benchstat/stage9)。

### 每條指令做了什麼

改動前在 arm64 的 Linux 容器裡對每個工作量做 profile（[profile-baseline-9df66e8](../implementation/evidence/W-17-vm/benchstat/stage9/profile-baseline-9df66e8)，只看比例）。以 `$s = $s + $i` 為例，兩邊做的事：

| | Phego（改動前） | PHP 8.5.12 |
|---|---|---|
| 指令數 | 4 條：兩條 Load 把變數複製到暫存器，Binary，Store 寫回變數 | 2 條：ADD 直接讀兩個變數（`ZEND_ADD_SPEC_TMPVARCV_TMPVARCV_HANDLER`，zend_vm_execute.h 第 14559 行），ASSIGN |
| 每條指令的固定工作 | 記下 pc、步數加一並和下次檢查的步數比較、檢查 pc 範圍、`switch` 分派、檢查 kill 清單 | 跳到下一個 handler |
| 值的搬移 | 每次 72 bytes | 每次 16 bytes |
| 型別判斷 | Binary 呼叫 `fastBinary`，再依運算分支 | 兩次比較，handler 依運算元種類事先分好 |
| 中斷檢查 | 回邊、呼叫、回傳與 Checkpoint 各查一次 context 的 channel | 回邊與呼叫讀一個旗標（`ZEND_VM_LOOP_INTERRUPT_CHECK`） |
| 釋放暫存器 | kill 清單逐一檢查，純量什麼都不做 | 純量的暫存器不需要釋放 |

profile 的比例：整數迴圈有 61% 在指令迴圈本身、14% 在 kill、10% 在 `fastBinary`。陣列讀寫有 32% 在 `claimValues` 與它呼叫的 `pendingValues`。方法呼叫有 27% 在釋放物件的路徑上，其中查 GC 候選根的 map 約 12%。函式呼叫有 27% 在返回時的 frame 清理。

PHP 自己也合併指令並依型別分 handler，例如 `ZEND_IS_SMALLER_LONG_SPEC_TMPVARCV_CONST_JMPNZ` 把整數比較和條件跳躍做成一個 handler，`ZEND_PRE_INC_LONG_NO_OVERFLOW_SPEC_CV_RETVAL_UNUSED` 是結果沒人用的整數遞增。

### 採用的四項

每一項的時間是 stage9-pair 在兩種 runner 上的結果，只列 benchstat 判定有差異的工作量。

| 項目 | commit | amd64 | arm64 |
|---|---|---|---|
| 合併指令 | `1dde03e` | arith −67.7%，generator −27.9%，array_foreach −22.9%，其餘 −7.9%～−18.3% | arith −77.0%，generator −32.5%，call −31.8%，其餘 −11.0%～−26.0% |
| 已屬於本請求的值不走圖 | `ef6ad85` | array_rw −28.4%，array_foreach −24.3%，array_assoc −19.1%，method −14.3%，closure −8.7% | array_rw −30.2%，array_foreach −27.3%，array_assoc −19.7%，method −14.2%，closure −8.3% |
| 記住上一個 GC 候選根 | `fd735be` | method −10.4%，closure −6.1%，array_rw −2.4% | method −15.1%，closure −7.3%，array_rw −3.0% |
| frame 沒有東西要釋放時跳過 | `9f127ce` | recursion −17.5%，call −13.5%，closure −7.9%，method −4.9% | recursion −18.4%，call −13.3%，closure −8.4%，method −5.4% |

**合併指令。** `NewProgram` 為每個函式多建一份和指令等長的 `quick`，指令迴圈從它分派。它只在一段可以合併的序列的第一條指令上不同：`[Load 或 Const] [Load 或 Const] Binary [Store 或 Branch]` 換成 `opQuickBinary`，結果暫存器馬上就沒人用的 IncDec 換成 `opQuickIncDec`。原本的指令留在 `f.code`，所以跳進序列中間、例外處理、backtrace 與所有讀 frame 指令的函式看到的都是格式裡的指令。

- 合併指令先檢查序列裡每一條指令都會走最單純的路徑：運算元是整數、不是參照、變數有定義、沒有溢位、會被覆寫或略過的暫存器與變數裡沒有需要釋放的值、步數檢查不會落在序列中間。任何一項不成立時，它什麼都還沒改，迴圈改執行原本的第一條指令，之後的指令照舊逐條執行。
- 檢查都成立時，它做完整段序列，照序列的指令數計步，回邊的 Branch 照原本的條件檢查取消。步數、步數上限與取消被看見的位置都和逐條執行相同。
- 序列裡 Load、Const 寫的暫存器，以及被 Store 或 Branch 用掉的結果暫存器，都不寫。只有 liveness 分析已經把這個暫存器列進最後一次讀它的指令的 kill 清單時才合併，沒有 liveness 的函式不合併。kill 清單本來就不清純量，所以差別只在一個沒人會讀的暫存器裡留的是哪個純量。
- 第一階段量過比較加分支的合併，結論是沒有好處。那次只省一次分派。這次省的是整段序列的值搬移、kill 檢查與分派，所以結果不同。

**已屬於本請求的值不走圖。** `release` 與 `assignPHP` 對每個值呼叫 `claimValues`，它是 variadic 呼叫，建一個 closure，再用 type switch 走一遍。對純量，以及 owner 已經是這個 heap 的陣列、參照與物件（物件還要在它的 handle 上是活的），這趟走訪接受這個值，也沒有東西要認領。`heap.owned` 用固定時間做同樣的判斷，其他的值照舊走完整的檢查。這是同一個檢查的另一種寫法，接受與拒絕的值沒有變。

**記住上一個 GC 候選根。** `release` 把計數還大於零的陣列與物件交給回收器的候選根緩衝，這是以 interface 為鍵的 map。迴圈裡反覆讀同一個變數時，每次都查同一個鍵。heap 現在記下最近一次確認在緩衝裡的陣列與物件各一個，遇到同一個就不查。項目只會在 `dropRoot` 與請求結束時離開緩衝，這兩處都清掉記下的值，所以緩衝的順序不變。PHP 的解構順序取決於這個順序。

**frame 沒有東西要釋放時跳過。** 每個 frame 結束時，`releaseUnwound` 會解碼目前指令用到的暫存器、查 unwind 表、掃過所有暫存器。它只釋放裝著陣列、物件或參照的暫存器，以及這個 frame 開始但還沒呼叫的 call。兩者都沒有時它什麼都不做，現在先檢查這個條件。

### 移動或改寫的檢查

沒有檢查被拿掉。兩項有變化，都是等價的改寫：

- `claimValues` 的所有權檢查：`heap.owned` 回傳真的每一種值，`pendingValues` 都直接接受而且沒有東西要認領。`TestOwnedAgreesWithPendingValues` 對 18 種值比對兩者，包含別的請求的、已釋放的、handle 過期的與 nil 的值。
- 合併指令的步數與取消檢查：序列中間不會有步數檢查時才合併，回邊的取消檢查位置不變。`TestVMQuickenedMatchesPlain` 把 12 個檢查用的程式與 12 個工作量在有無合併下各執行一次，檢查用的程式在每個步數上限下比對結束方式、輸出、回傳值與步數。`TestVMQuickenedCancelledMidRun` 在每一次輸出時取消，比對停下的步數。

每次指定都做的 `runtimeCheck`（heap 是否關閉、執行是否已停止、context 是否取消）沒有動。

### 沒有採用與還沒做的

- **`value` 的大小**：沒有做。合併指令之後，整數迴圈幾乎不再搬值，profile 上最大的項目換成所有權檢查、候選根與 frame 清理，所以先處理它們。不用 `unsafe` 時，三個指標欄位只能合成一個 interface，值最小約 32 bytes，要改約 780 處欄位存取，每次取指標多一次型別比對。要先做只換表示法的原型，量過再決定。
- **減少取消檢查**：沒有做。迴圈每一圈在回邊與 Checkpoint 各查一次 channel，兩次之間沒有執行任何程式。省掉其中一次不影響同步取消的結果，但非同步取消被看見的位置最多晚一圈，這改變取消的行為，需要先決定。
- **浮點運算的合併**：沒有做。合併指令只處理整數，浮點迴圈每個序列先檢查失敗再走原路。float 工作量在這一批之後是 27～37 倍，是最慢的一項。
- **`fastBinary` 與合併指令共用整數運算**：沒有做。兩份邏輯相同，共用要在 `fastBinary` 多一次呼叫。現在由 `TestVMQuickBinaryMatchesFastBinary` 在 64 與 32 位元的溢位與除法邊界上比對兩者。

### 觀察到的退步

合併指令那一項讓 `BenchmarkVMDispatch` 與 `BenchmarkVMFrames` 的 fib 在 amd64 慢 5.5%～6.0%、arm64 慢 2.1%～2.3%。這兩個是手寫 bytecode 的遞迴，PHP 原始碼編出來的 recursion 工作量在同一次量測快 17.4% 與 24.1%。frame 清理那一項之後，fib 比合併前快 12%～13%。原因沒有查，可能是程式碼位置，也可能是手寫的 bytecode 走到檢查失敗的路徑。

### 和 PHP 的比值

改動前是 commit `9df66e8`（runtime 和 main `3d63409` 相同），改動後是 `2fdfa4c`。兩次的 amd64 runner 是不同的 CPU，PHP 自己的時間差了將近一倍，所以只比比值。float 是後來加的工作量，沒有改動前的數字。

| 工作量 | amd64 改動前 | amd64 改動後 | arm64 改動前 | arm64 改動後 | 改動後對 PHP JIT（amd64／arm64） |
|---|---|---|---|---|---|
| arith | 23.4 | 5.8 | 27.4 | 6.2 | 28.5／25.2 |
| float | | 27.3 | | 36.8 | 241.7／311.4 |
| concat | 16.0 | 11.1 | 14.9 | 12.2 | 14.0／19.9 |
| array_rw | 42.2 | 23.1 | 50.6 | 25.9 | 92.4／93.8 |
| array_assoc | 29.0 | 17.8 | 29.1 | 18.5 | 69.8／57.1 |
| array_foreach | 31.7 | 15.5 | 34.5 | 18.6 | 60.8／51.7 |
| call | 22.8 | 14.6 | 25.5 | 14.9 | 58.9／44.9 |
| recursion | 20.8 | 14.1 | 21.0 | 12.9 | 33.1／27.8 |
| method | 29.0 | 19.4 | 32.0 | 18.4 | 126.6／72.5 |
| closure | 22.1 | 15.7 | 26.0 | 14.9 | 46.6／34.0 |
| generator | 11.2 | 7.9 | 13.5 | 9.1 | 11.1／10.9 |

空程式一次執行，Phego 約 5,000～6,000 ns，PHP 約 10 ns。這是建立與清理一次執行的成本，上表已經扣掉。

main `3d63409` 對 `2fdfa4c` 的累計前後對照（[final-2fdfa4c](../implementation/evidence/W-17-vm/benchstat/stage9/final-2fdfa4c)，amd64 是 EPYC 9V45）：arith 快 70.7% 與 76.9%，array_rw 快 45.5% 與 48.5%，call、method、closure 與 array_foreach 快 40%～45%，recursion 快 33.6% 與 38.0%，generator 快 30.9% 與 32.5%，concat 快 14.2% 與 17.3%。float 沒有可合併的序列，每個序列都先檢查失敗一次，累計仍快 12.6% 與 16.4%，所以檢查失敗的成本沒有讓它比改動前慢。W-14 的 `ExecutionCall` 快 15.8% 與 15.4%。

### 還差多少、要靠什麼

改動後的 profile 在 [profile-9f127ce](../implementation/evidence/W-17-vm/benchstat/stage9/profile-9f127ce)。每個工作量剩下的主要成本：

| 工作量 | 剩下的成本 | 需要的工作 |
|---|---|---|
| arith | 合併後每圈約 11 次分派，每次分派的固定工作與通用的合併指令裡依模式分支 | 依運算元種類分出專用的合併指令，再來是 W-37 原生編譯 |
| float | 沒有合併，每個序列先失敗一次 | 合併指令加上浮點與整數混浮點 |
| concat | Go 的字串串接每次配置並複製，垃圾回收 | 可原地附加的字串表示 |
| array_rw、array_assoc | ArraySet 經過 `storeElement`、`runtimeCheck`、鍵的正規化與 `assignPHP` 多層呼叫 | 整數鍵與字串鍵的專用路徑，檢查每次指定的 `runtimeCheck` 能不能交給 VM 既有的取消檢查 |
| array_foreach | IterNext 與 IterKey 各一次分派，值複製到暫存器再 Store | 走訪加賦值的合併指令 |
| call、recursion、closure | 進出 frame 時清 72 bytes 的值、每次呼叫與返回各查一次取消、參數經過引數堆疊 | 縮小 `value`，Load 加 Push 與函式開頭的合併 |
| method | 上面呼叫的成本，加上 `$this` 與物件的參照計數、屬性的 inline cache 查找 | 同上，加上屬性讀寫的專用路徑 |
| generator | 恢復與 `yield` 的固定成本 | 第八階段 B 留下的恢復路徑 |

這些都是直譯器裡的工作。照這一批的幅度推估，直譯器做完後大約能到 PHP 直譯器的 3～5 倍，這是估計，沒有量過。要贏過開啟 JIT 的 PHP，需要 W-37 的原生編譯與 W-47 的 JIT。

### 獨立審查

dispatch 的 level 1（agy 的 Opus）回報第三方額度用完，level 2（Codex）沒有符合條件的模型，所以由內建的 Opus 在全新的 context 裡審查，只拿到需求與程式碼。審查者寫了 12 個 PHP 探測與 13 個縮小的工作量，在 64 與 32 位元、每一個步數上限下比對有無合併的結果，全部相同。它沒有找到行為差異，也沒有找到被拿掉的檢查。找到的問題都修了：

- **P2**：benchmark 的合併候選 `fusedProgram` 只改了 `f.code`，迴圈改從 `quick` 分派之後，`BenchmarkVMDispatch/fused` 與 `TestVMCandidatesAgree` 實際執行的是合併指令的版本。現在兩份都換，`TestVMFusedCandidateIsDispatched` 在修正前會失敗。上面各項的 fused 數字因此不採用。
- **P3**：步數上限的掃描對超過 700 步的程式只抽樣，commit `1dde03e` 的說明卻寫每個上限。現在檢查用的程式掃每一個上限，只有上萬步的工作量抽樣。原本的取消測試只測一開始就取消，補了 `TestVMQuickenedCancelledMidRun`。
- **P3**：`quicken` 在右運算元的暫存器與來源索引都是 0 時可能比對兩次。liveness 會在寫入處就把這種沒人用的寫入列進 kill 清單，所以編譯出來的程式走不到，現在用運算元的模式排除。
- 量測方法的四點：PHP 沒有開 OPcache 與 JIT（加了 JIT 一欄並在表格註明）、前後對照每輪固定先跑改動前（改成輪流）、沒有檢查失敗的工作量（加了 float）、benchstat 原始輸出沒有扣掉空程式（寫進腳本說明）。Go 的垃圾回收用到其他核心這一點沒有另外量，列在上面的限制。
- 成本相同的改進採用一項：frame 沒有東西要釋放的檢查移進 `releaseUnwound`，另外兩個呼叫者也受益。

## 階段九 B

進行中。bytecode 格式不變，仍是 1.10。對應 REQ-001、REQ-025、REQ-026，T-029～T-032 維持 `not_run`。

### 驗收條件

專案負責人於 2026-11-30 決定：直譯器本身，不靠 W-37 原生編譯或 W-47 JIT，在每一個工作量上都要比 PHP 8.5.12 的 `php -n` 快五倍，也就是每個元素的時間不超過 `php -n` 的 0.2 倍，amd64 與 arm64 的 runner 都要達到。這是這一階段的驗收條件。之後每個效能階段與新功能，都不能讓任何工作量退回 0.2 倍以上。只有專案負責人可以放寬它。

`tools/vmbench_table.py` 的表格多了兩欄：每個工作量的 0.2 倍是多少 ns，以及有沒有達到。表格最後列出還沒達到的工作量。

### 用 Go 寫的直譯器最快能到哪裡

動手前先量兩個下限，和 Phego、PHP 在同一台 runner、同一批輪次裡量（`BenchmarkVMWorkloadFloor`，`internal/runtime/vm_floor_bench_test.go`）：

- **Go 原生**：把工作量直接寫成 Go 函式，交給 Go 編譯器。保留 PHP 語意需要的檢查：整數溢位，以及每個回邊與每次呼叫讀一次取消旗標。用 Go 寫的直譯器不可能比它快。
- **理想直譯器**：把工作量手工編成一個只做分派的直譯器的指令。暫存器不裝箱（int64 與 float64 直接存放），運算元的型別事先已知，常數折進指令，比較和條件跳躍合成一條，迴圈裡除了分派什麼都沒有。這是型別特化、不裝箱、合併指令全部做完之後，分派本身的成本。

workflow run 46384606371，commit `4707bf0`，10 輪的中位數，單位是每個元素的 ns：

| 工作量 | runner | `php -n` | 0.2 倍的目標 | Go 原生 | 理想直譯器 | 理想直譯器 ÷ PHP |
|---|---|---:|---:|---:|---:|---:|
| arith | amd64 | 11.7 | 2.34 | 3.32 | 10.86 | 0.93 |
| arith | arm64 | 16.5 | 3.31 | 3.75 | 12.85 | 0.78 |
| float | amd64 | 9.3 | 1.86 | 1.20 | 5.87 | 0.63 |
| float | arm64 | 13.7 | 2.74 | 1.92 | 6.50 | 0.47 |
| call | amd64 | 8.2 | 1.64 | 1.42 | 沒有寫 | |
| call | arm64 | 17.8 | 3.56 | 1.97 | 沒有寫 | |
| recursion | amd64 | 8.0 | 1.60 | 1.12 | 4.67 | 0.58 |
| recursion | arm64 | 15.9 | 3.18 | 1.18 | 6.89 | 0.43 |

從這張表讀到三件事：

- arith 的目標比 Go 原生還低。迴圈每圈有兩次整數取餘數，Go 編譯器編出來的機器碼每圈要 3.32 與 3.75 ns，目標是 2.34 與 3.31 ns。任何用 Go 寫、執行時才解讀指令的做法都到不了。
- 理想直譯器是 `php -n` 的 0.43～0.93 倍，沒有一格到 0.2 倍。arith 每圈執行 7 到 8 條指令，每條約 1.4～1.7 ns，這是 Go 的 `switch` 分派加上陣列邊界檢查的成本。Phego 的直譯器還要計步、維持可以回報的 pc、處理參照與解構，只會比它慢。
- float 與 recursion 的目標落在 Go 原生與理想直譯器之間，只有產生機器碼才到得了。call 沒有寫理想直譯器，它的目標離 Go 原生只差 1.2 與 1.8 倍。PHP 自己的 tracing JIT 在這四個工作量是 1.2～7.4 ns，目標和它同一個量級。

所以在這四個工作量上，0.2 倍不是直譯器能達到的數字，要靠 W-37 或 W-47 產生機器碼。這是量測得到的結論，已回報專案負責人，驗收條件由他決定，這裡不改。其他七個工作量（字串、陣列、方法、closure、generator）沒有寫下限，PHP 在這些工作量花的時間多半在雜湊表與字串配置，直譯器的分派占比較低，還不能下同樣的結論。

還有一種做法能讓表上的數字達標：這些工作量沒有輸入，可以在編譯時整個算完。這只對沒有輸入的程式有效，真實請求不會變快，所以沒有採用。

原始輸出在 [benchstat/stage9b/floor-4707bf0](../implementation/evidence/W-17-vm/benchstat/stage9b/floor-4707bf0)。

### 一次執行的固定成本

空程式一次執行，改動前在 runner 上是 3,824 ns（amd64）與 5,056 ns（arm64），配置 9,440 bytes、22 次。profile 顯示幾乎都是配置與隨後的垃圾回收：16 個 frame 物件約 4.9 kB，三個堆疊各自的第一塊，`execution`、`vmState`、heap 與它的候選根 map，以及 `Request.Close` 的 goroutine 與 channel。

**採用：frame 與堆疊的第一塊從 pool 取用**（commit `82ba8de`，`vm_scratch.go`）。一次執行從 `sync.Pool` 拿一塊 `vmScratch`，裡面是 16 個 frame 物件、列出它們的 slice，以及值、位置、元素三個堆疊的第一塊，結束時還回去。

- 請求之間不會經由它共用任何狀態。還回去之前整塊清成零。請求沒有正常關閉，或 Go 堆疊上還有巢狀的指令迴圈時，這一塊不還，交給垃圾回收，和改動前一樣。
- `Run` 回傳之後，`vmState` 以外沒有東西指向這一塊：結果裡是匯出的快照與字串，generator 的 frame 有自己的儲存，heap 已經關閉。
- heap、`execution` 與 `vmState` 照舊每次新配置。每個值的 owner 檢查比對的是 heap 的位址，重用 heap 會讓上一個請求留下的值通過檢查。
- `TestVMScratchConcurrentRuns` 從 16 個 goroutine 交錯執行 8 個以不同方式結束的程式（正常結束、未捕捉的例外、`exit`、步數上限中斷而 frame 還在、40 層呼叫、generator），每次的結果都要和單獨執行相同，以 `-race` 執行。`TestVMScratchRecycledZero` 檢查還回去的那一塊是零，沒有正常關閉時則原封不動、不進 pool。

本機（Apple M3）空程式從 2,242 ns、9,440 bytes、22 次配置降到 1,766 ns、3,248 bytes、12 次。

**沒有做到降一個數量級。** 剩下的 12 次配置是 `execution`、heap 與它的 map、`vmState`，以及 `Request.Close` 每次開的 goroutine 與 channel。`Close` 用 goroutine 是為了讓呼叫者在宿主的釋放函式不配合時仍能在期限內返回，拿掉它會改變清理的行為，需要專案負責人決定。PHP 這一邊每個請求的對應成本（FastCGI 下處理一個空請求）還沒有量：固定映像只有 `php` 與 `php-cgi`，沒有 `php-fpm`。

### 浮點的合併指令

**採用**（commit `c2e7a83`）。`opQuickBinary` 原本要求兩個運算元都是整數，float 工作量的每個序列都先檢查失敗再逐條執行。現在一個運算元是浮點、另一個是浮點或整數時，結果留在浮點的運算也合併：`+`、`-`、`*`、`<`、`<=`、`==`、`!=`、`===`、`!==`。PHP 把整數運算元轉成 double 再算，`===` 與 `!==` 另外比較兩邊的型別。浮點的 `%` 與位元運算會轉型、可能發出警告，照舊走原路。

序列的檢查沒有變：不是參照、變數有定義、沒有需要釋放的值、步數檢查不落在序列中間，任何一項不成立時什麼都還沒改。

`TestVMQuickenedMatchesPlain` 加了 `floatedges`：20 個整數與浮點值兩兩配對，涵蓋 2^53+1、`PHP_INT_MAX`、-0.0、最小的 subnormal、1e308、INF 與 NAN，每一對做上面九種運算，各寫進變數一次、當分支條件一次，在有無合併、700 個步數上限下比對。它的 4,267 行輸出和固定的 arm64、amd64 映像裡 PHP 8.5.12 印出的相同。

本機 float 工作量從每個元素 247 ns 降到 66 ns。

### 把合併指令串成一條快速路徑

**採用**（commit `5d760fa` 與 `1e76199`，`vm_fast.go`）。合併指令之後，arith 每圈仍有 11 次分派，在 arm64 的 runner 上每次約 9 ns：指令迴圈每次分派的固定工作、一次函式呼叫，以及每次執行都重新解讀運算元的模式。

`NewProgram` 現在把一個函式裡的合併指令，連同 Jump 與 Checkpoint，事先解成一串 `fastOp`。運算元是 frame 視窗裡的位置，下一步是另一個 `fastOp`。指令迴圈在後面還接著別的 `fastOp` 的合併指令上進入這一串（`opFast`），`runFast` 一個接一個執行，不回到指令迴圈。

- 每個 `fastOp` 就是一個合併指令、一個 Jump 或一個 Checkpoint，檢查的條件和原本相同：運算元是數字、沒有溢位、目的地沒有需要釋放的值、步數檢查不落在序列中間。任何一項不成立時，它什麼都還沒改，從自己的 pc 離開這一串，指令迴圈照舊執行那個合併指令。
- 步數照序列的指令數計算。每個 Checkpoint、每個往回的 Jump 與 Branch 照舊檢查取消，pc 與步數和逐條執行相同。往回的 Jump 接著 Checkpoint 時合成一個 `fastOp`，兩次檢查都還在，各自計步。
- 整數結果寫進原本就是整數的位置時，只寫 8 bytes 的欄位，不寫整個 72 bytes 的值。
- 右運算元是整數常數時有專用的 `fastOp`，常數放在裡面，只檢查左運算元的型別。
- frame 多一個 `win` 欄位，是暫存器與區域變數合起來的那一段。generator 的 frame 用自己的儲存。

**移到入口的兩項檢查。** 合併指令每次執行都檢查這兩件事，快速路徑改成進入時檢查一次。`fastOp` 不寫位置暫存器，也只寫純量，所以進入時成立就一路成立：

- 序列讀的位置暫存器，指向的是這個函式的 Local 指令給它的那個區域變數（`fastLocs`）。
- 沒有任何值暫存器裝著陣列、物件或參照。合併指令略過暫存器的寫入，前提是那些暫存器裡沒有需要釋放的值。這項檢查比原本嚴：原本只看序列用到的暫存器，現在看全部，不成立時退回原本的合併指令。

`TestVMQuickenedMatchesPlain` 與 `TestVMQuickenedCancelledMidRun` 改成三方比對：快速路徑、只用合併指令、逐條執行。新增的 `intedges` 把每種整數運算套在 16 個邊界整數的兩兩配對上，運算元分別放在變數與常數，結果分別寫進變數與當分支條件，在 64 與 32 位元的 profile 都跑，它的 5,482 行輸出和固定的 arm64、amd64 映像裡 PHP 8.5.12 印出的相同。快速路徑自己的 64 位元乘法由 `TestMulExact64MatchesPHPNum` 和一般路徑用的 `phpnum.MulExact` 比對。

本機（Apple M3）arith 從每個元素 75 ns 降到 34 ns，float 從 66 ns 降到 41 ns。runner 上的數字見下一節。

### 呼叫的開頭與引數

**採用**（commit `347e2f4`）。`add($s, $i)` 一次呼叫約 14 次分派：呼叫端兩條 Load、兩條 Push 與 Call，被呼叫端兩條 Local、兩條接收參數的 Store，然後才開始做事。

- `opQuickPrologue` 放在函式的第 0 條指令，一次做完所有 Local 與接收參數的 Store。只收沒有預設值、沒有宣告型別的參數，那兩種的 Store 另外要快取預設值或檢查型別。它先確認每一條 Store 都走最單純的路徑（純量引數，寫進沒有東西要釋放的變數），步數檢查也不落在中間，否則逐條執行。位置暫存器在檢查之前就寫好，檢查失敗時逐條執行的 Local 會再寫一次同樣的值，所以看不出差別。
- `opQuickArgs` 放在 Call 前面的第一條 Load，把那幾個變數依序當成引數送出，接著在同一輪直接執行 Call 這條指令，frame 的 pc 停在 Call 上，backtrace 的行號不變。變數未定義（Load 會發警告）、是參照、或裝著陣列或物件時，逐條執行。Load 寫的暫存器沒有寫：每條 Push 的 kill 清單都列了它對應的 Load 寫的暫存器。

步數照指令數計算，Call 照舊檢查取消。`calls` 測試程式涵蓋純量、未定義、參照、陣列與物件引數，預設值、型別與傳參照的參數，引數太少，呼叫中執行的解構子，遞迴、static 變數與 closure，三方比對每一個步數上限，輸出和兩個映像的 PHP 8.5.12 相同。

### 陣列元素的讀寫

**採用**（commit `283e39b` 與 `5edeb58`）。

**讀取。** `[Load 陣列] [Load 鍵] ArrayGet` 原本三次分派，把陣列的值複製進暫存器，取得一個持有者再放掉。`opQuickElemGet` 直接從變數讀元素，條件是：變數裝著這個請求的陣列而且不是參照，鍵是整數或字串而且存在，元素是純量，用到的暫存器都是純量。鍵不存在（會發警告）、鍵是浮點或 null、元素是參照、陣列或物件、容器不是陣列時，逐條執行。

原本的 Load 與 kill 一取一放之後，持有者計數不變，但會把陣列登記成循環回收的候選根。合併後照樣登記，所以候選根緩衝的內容與請求結束時解構子的順序都沒有變。

**寫入與附加。** `$a[$k] = $v` 與 `$a[] = $v` 原本經過 `setElementPHP` 或 `appendValue`：三次 `runtimeCheck`、四次 `claimValues`、一個 closure、`separate`、鍵的轉換與 `assignPHP`。`arrayOverwrite` 與 `arrayPush` 直接處理最常見的情況：純量的值（暫存器，或有定義而且不是參照的變數），以整數或字串鍵寫入或附加，陣列屬於這個請求、只有這個變數持有、不是參照，目標元素是純量或還不存在。其他情況照舊走一般路徑：共用的陣列（要複製）、元素是參照、陣列或物件（要釋放）、鍵是 null、bool 或浮點（要轉換，可能發警告）、值未定義（要發警告）、容器不是陣列。

**`runtimeCheck` 的處理。** 一般路徑對這種寫入做的檢查，除了兩項以外都不可能失敗、也沒有作用：容器是陣列、值屬於這個請求、陣列有持有者而且只有一個（所以不複製）、鍵轉換後不變、元素找得到或以 null 新增、純量蓋掉純量不必取得或釋放任何東西。會結束執行的兩項留著，順序不變：執行是否已停止，以及 `runtimeCheck`（heap 是否關閉、執行是否停止、context 是否取消）。`runtimeCheck` 只做一次，一般路徑在 `separate` 與 `assignPHP` 裡重複做的那兩次之間沒有執行任何 PHP 程式。差別只在非同步取消剛好落在這幾次檢查之間時：一般路徑不寫入就結束，直接路徑寫完這一個元素，在下一個取消檢查結束。這和取消晚幾奈秒到達的結果相同。它沒有交給 VM 的取消檢查涵蓋，仍然每次寫入都檢查。

`elemget` 與 `arraywrite` 兩個測試程式涵蓋各種鍵與值、共用的陣列、指向陣列與元素的參照、裝著有解構子的物件的元素、null、false 與字串容器、下一個索引已滿、`foreach` 中寫入與巢狀寫入，三方比對每一個步數上限，輸出和兩個映像的 PHP 8.5.12 相同。

本機 array_rw 從每個元素 316 ns 降到 137 ns，array_foreach 從 187 ns 降到 118 ns，array_assoc 從 475 ns 降到 340 ns，call 從 143 ns 降到 121 ns。

### 第二批：返回、字串串接與 `$this` 的屬性

第一批（#155）合併後繼續。三項都採用，每項的原因、移動的檢查與測試寫在 commit 裡，這裡記重點。

**單純 frame 直接返回**（`2f12728`、`79a7138`、`d6deaff`）。進出 frame 占 call 與 recursion 的 profile 約四成。`pop` 每次都建閉包、掃暫存器、清四段 slice 並寫入屏障，逐項檢查 `$this`、closure、多餘引數、未完成的 finally 與呼叫。`retSimple` 處理沒有東西會釋放到零的 frame：沒有 generator、未完成的 finally、多餘或收集的引數、未呼叫的 call、留在堆疊上的引數，視窗與呼叫端的目的地都只有純量，`$this` 與 closure 物件不存在或還有別的持有者。這種 frame 在 `pop` 裡不會執行任何 PHP 程式，`retSimple` 照同樣的順序還回視窗、放掉 `$this` 再放掉 closure、寫回結果。視窗的格子只把 kind 與「明確 unset」旗標歸零，字串指標也清掉，其他欄位沒有指標，下一次寫入會蓋掉。獨立審查逐一查了讀取未定義格子的程式，都只看 kind。`push` 改成逐欄位比較待進入的資訊，被搬走的引數只有含複合值時才清。

**字串原地附加**（`04fc466`、`79a7138`、`60083c5`）。`$buf .= 'ab'` 每次複製整個 `$buf`，concat 工作量每次執行配置 4.3 MB。`join` 現在保留四個緩衝區，各自追一個正在變長的字串，背後留有空間：`a` 是某個緩衝區上次做出的字串時，`b` 直接接在後面；`a` 是最近四個結果之一時，接手最久沒用的緩衝區。交出去的字串位元組不會再被寫：`strings.Builder` 只在尾端附加，`Reset` 讓舊的緩衝區留給已經交出去的字串。超過 4 MiB 的結果照舊走可以取消的分段複製。這個狀態在第一次串接時才配置，空程式不必負擔。`TestVMJoinKeepsHandedOutStrings` 隨機走 4,000 步，每一步都檢查之前交出去的每個字串沒變。已知缺口的「字串串接每次都複製整個字串」因此移除。

**`$this` 的屬性讀寫**（`b2bb4e2`）。`$this->p` 原本是 `This` 加 `PropGet` 或 `PropSet` 兩條指令，`This` 取得一個持有者，kill 清單再放掉。合併後在屬性的 inline cache 命中、值與屬性都是純量時直接讀寫，候選根照 `heap.release` 的方式登記，請求結束時的解構順序不變。

**測試**。`unquickened` 也關掉直接返回（`vmFunction.plainReturn`，只有測試會設），所以每個三方比對的測試程式都拿直接返回和 `ret` 比。新增的 `returns`、`appends`、`thisprops` 程式的輸出和 arm64、amd64 映像的 PHP 8.5.12 相同。

**第五次獨立審查**（`cc3626d..b2bb4e2`）另寫五個程式，在三種執行方式、每個步數上限、120 次輸出時取消下比對，並和關掉緩衝區的串接比對，都相同，也和 arm64 映像的 PHP 相同。它找到的一個 P3（死掉的字串被留住）與兩項成本相同、效果更好的做法都改在 `79a7138`。

**試過、沒有採用**：大陣列的 bucket 塊從 21 個加大到 42、85 個，本機配置次數從 128 降到 59，但時間看不出差別。

**機器碼排列的影響**。直接返回單獨量時（run 47375798946），arm64 的三個陣列工作量慢 2.1%～4.6%，那些迴圈裡沒有呼叫。把返回的選擇收進一個函式、讓指令迴圈本身和改動前一樣大（`d6deaff`）之後，陣列回到沒有差異，但手寫 bytecode 的 `VMDispatch` 與 `VMFrames` 在 arm64 慢 4%～9%（只比 `b2bb4e2` 與 `d6deaff` 的 run 47386422123）。兩種寫法各自讓不同的迴圈變慢，原因推測是指令迴圈的機器碼排列，沒有看機器碼確認。採用 `d6deaff` 的寫法，因為 PHP 工作量的退步較少。

main `cc3626d` 對 `60083c5`（run 47386405691，amd64 是 Xeon 6975P）：

| 工作量 | amd64 | arm64 | 對 `php -n`（amd64／arm64） |
|---|---|---|---|
| concat | −48.7% | −38.4% | 7.1／7.4 |
| method | −25.5% | −26.4% | 14.1／13.4 |
| recursion | −19.0% | −17.5% | 11.3／10.4 |
| call | −16.9% | −13.4% | 13.1／11.4 |
| closure | −8.7% | −7.6% | 14.0／13.8 |
| array_assoc | −0.4% | +0.4% | 12.5／13.4 |
| arith | −0.5% | +0.4% | 3.1／2.6 |
| float | **+1.2%** | +0.2% | 3.9／3.5 |
| array_rw | 沒有差異 | **+1.0%** | 10.0／10.8 |
| array_foreach | 沒有差異 | 沒有差異 | 10.7／11.0 |
| generator | **+2.2%** | 沒有差異 | 9.2／9.1 |
| 空程式 | −2.4% | 沒有差異 | |

比值一欄來自同一個 run 的 workloads-vs-php 工作，它的 amd64 runner 和前後對照不一定是同一種 CPU。沒有一個工作量達到 0.2 倍。手寫 bytecode 的 `VMDispatch` 在 arm64 慢 0.3%～5.6%，`VMGenerators/foreach` 在 amd64 慢 1.9%。

### 還沒做的

- **陣列的表示法**：array_foreach 與 array_rw 剩下的成本主要是每個元素一個 `*bucket`：插入時配置、寫入屏障與 GC 掃描約占三成。要大幅改善得換成不含指標的緊密陣列，這會動到所有陣列操作。
- **呼叫**：closure 的 `callPending`、`resolveCallable` 路徑，以及引數是運算式（`fib($n - 1)`）時的合併。
- **型別推論**：快速路徑仍在執行時檢查每個運算元的型別，暫存器也還是 72 bytes 的值。
- `value` 表示法的原型、`foreach` 走訪的合併、generator 的恢復路徑。
- **指令迴圈的排列**：每加一個 case 就可能讓不相關的迴圈慢幾個百分點，原因沒有確認。

### 第三批：試過把罕用指令移出迴圈，沒有採用

第二批之後的假設是迴圈太大，機器碼排列容易被新增的 case 推動。`e746cae` 把八個很少執行、程式碼又大的 case（只給 benchmark 候選用的合併比較跳躍、參數預設值、static 初始化、`exit`、`Leave`、`EndFinally`、建立 generator、`new`）搬到 `coldOp`，由迴圈的 `default` 呼叫，迴圈少了約 160 行，行為照搬，整套測試通過。

main `d27ca59` 對 `e746cae`（run 47395480785，amd64 是 Xeon 6975P）：PHP 工作量的幾何平均慢 1.0% 與 0.8%，amd64 上 call +2.7%、method +2.0%、closure +1.5%，generator −3.7%；手寫 bytecode 的 `VMDispatch` 與 `VMFrames` 在兩種 runner 上慢 1%～7.5%。迴圈變小沒有讓排列穩定，假設不成立，已還原（`1ee407e`）。原始輸出在 [benchstat/stage9b/16-cold-d27ca59-e746cae](../implementation/evidence/W-17-vm/benchstat/stage9b/16-cold-d27ca59-e746cae)。

結論：幾個百分點的排列起伏目前沒有便宜的解法。之後的工作挑單項就能帶來遠大於這個起伏的改動，例如把陣列讀寫與呼叫也納入快速路徑，讓整個迴圈不回指令迴圈。

### 第三批：陣列、Store 與 `foreach` 進入快速路徑

array_rw 的第二個迴圈、array_assoc 與 array_foreach 的迴圈，每一圈都有指令不是快速路徑的操作，`fastCycles` 找不到留在快速路徑裡的迴圈，這些函式完全沒有建快速路徑。新增五種操作，每一種都只在一般指令會走的單純路徑上執行，否則在那一條指令離開快速路徑、什麼都沒改，由指令迴圈照舊執行：

- **`fElemGet`**（`aee950c`、`935adf6`）：`opQuickElemGet`，以及「`[Load 陣列變數] ArrayGet`、鍵在暫存器」（`$keys[$i % 8]`）。陣列屬於這個請求、鍵是 `plainKey` 接受的整數或字串、元素存在且是純量。候選根照 `heap.release` 的方式登記。
- **`fArraySet`**（`aee950c`）：沒有結果暫存器、容器是變數、kill 清單只有鍵與值暫存器的 ArraySet，判斷與 `arrayOverwrite` 相同（共用 `scalarWritePlan`）。會結束執行的兩項檢查（執行是否停止、`runtimeCheck`）每次寫入都做；任一項不成立就在 ArraySet 離開，指令迴圈執行它時會遇到同樣的狀態並照原樣結束。
- **`fStore`**（`935adf6`）：沒有接收參數、kill 清單最多只有來源暫存器的 Store，純量蓋掉純量；其他情況照舊走 `assignPHP`。
- **`fIterNext`、`fIterKey`**（`8e070a6`）：以值走訪陣列的 `foreach`。迭代器暫存器裡是陣列、下一個位置的元素存在、值（經過參照）與目標都是純量時，把位置往後移、寫入值或鍵。走完、遇到洞、以參照走訪、迭代器是物件或 generator，都在 IterNext 離開。
- **有 `foreach` 的迴圈只從 IterNext 進入**（`fastComponents` 為快速路徑的迴圈編號），入口指令帶著迭代器暫存器，指令迴圈在呼叫 `runFast` 之前先看它是不是陣列（`1a6f402`）。沒有這兩點時，走訪 generator 的迴圈每一圈都從本體進入快速路徑、又在 IterNext 離開，generator 工作量在本機從 162 ns 變成 180 ns。

`chainarrays`、`chainassoc`、`chainforeach` 三個程式在三種執行方式、每個步數上限下比對，輸出和 arm64、amd64 映像的 PHP 8.5.12 相同；中途取消的測試加了陣列讀寫與 `foreach` 的迴圈。

**第六次獨立審查**（`d27ca59..1a6f402`）手寫十個程式、隨機產生 300 個程式（有洞、走訪中 unset 與附加、共用的複本、指向元素的參照、別名、覆寫時印字的解構子、數字字串與 null、float、bool 鍵、未定義的值），在兩種寬度、每個步數上限、每個輸出上限、一開始取消、每次輸出時取消、每次 `ctx.Err()` 時取消下比對三種執行方式，全部相同，也和 PHP 逐位元組相同。兩個 P3 修在 `e1217ea`：`runFast` 開頭重複的迭代器檢查永遠不會成立，已拿掉；說明快速路徑會寫哪些東西的註解漏了 `fIterNext` 與 `fArraySet`。它建議的兩項還沒做：把 `$t = $v`（Load 加 Store）解成一個操作，以及把相鄰的 IterNext 與 IterKey 合成一個。

main `d27ca59` 對 `1a6f402`（run 47405790736，amd64 是 Xeon 6975P）：

| 工作量 | amd64 | arm64 | 對 `php -n`（amd64／arm64） |
|---|---|---|---|
| array_assoc | −40.6% | −52.3% | 8.1／6.4 |
| array_rw | −14.8% | −22.0% | 9.0／8.4 |
| array_foreach | −10.5% | −16.0% | 10.2／9.2 |
| arith | −3.2% | **+1.1%** | 3.0／2.7 |
| float | **+6.0%** | **+2.3%** | 4.5／3.6 |
| call | **+3.8%** | −0.4% | 11.0／11.3 |
| generator | **+1.0%** | **+0.9%** | 8.2／9.2 |
| 空程式 | **+2.7%** | **+0.6%** | |
| 其餘 | ±1.3% 以內 | ±0.9% 以內 | |

幾何平均快 1.9% 與 4.5%。float 在 arm64 慢 2.3%，從加入陣列讀寫的 `aee950c` 開始（run 47399747978），推測是快速路徑的 `switch` 變大，沒有確認；本機（Apple M3）和 main 交替量 float、arith、call，沒有變慢。generator 剩下的約 1% 是走訪 generator 時每一圈多一次分派：先分派到入口，再跳回原本的 IterNext，在知道迭代器型別之前避不開。

### 第三批：float 的退步與 amd64 的位置效應

專案負責人要求先找出原因再合併第三批。

**float 在 arm64 慢 2.3%：快速路徑的函式膨脹。** 比較 `d27ca59` 與 `1a6f402` 的 amd64 機器碼：陣列、Store、`foreach` 的操作內聯進 `runFast` 之後，它從 4,967 bytes 變成 9,305 bytes，堆疊區域從 216 bytes 變成 688 bytes，整數與浮點路徑上的值被擠到堆疊上。試過三種寫法：

| 寫法 | commit | 結果 |
|---|---|---|
| 浮點的加減乘與 `<`、`<=` 直接寫在 `runFast` 裡，放在整數路徑之後 | `7c121dc` | arm64 float −11.5%，amd64（Xeon 6975P）arith +8.2%（run 47464944120） |
| 讓兩個運算元指標只活在一般路徑裡 | `6cb7c11` | arm64 float +12.8%，amd64 generator +12%～+24%（run 47467102900），已還原 |
| 陣列讀寫、Store、`foreach` 五種操作改由不內聯的 `fastOther` 處理，`runFast` 只留一個呼叫點；浮點保留在 `runFast` 裡 | `c54f34d` | `runFast` 回到 5,710 bytes、堆疊 240 bytes（amd64），arm64 是 4,528 bytes、216 bytes |

main `d27ca59` 對 `c54f34d`（run 47469884930）在 arm64 上：float 沒有差異，arith +1.1%，recursion +1.0%，generator +0.7%，陣列三項快 13%～50%。

**amd64 的退步來自程式碼位置，不是第三批的程式碼。** `c54f34d` 在 Xeon 8573C 上 float +10.5%、call +8.6%、arith +7.0%、method +5.5%，而 call 與 method 的迴圈不會進快速路徑。依序排除：

1. 對齊：head 的指令迴圈從 64 bytes 邊界平移了 32 bytes。`7ffcff4` 補一個小函式讓它回到邊界，Xeon 6975P 上 call 仍 +4.5%、float +8.4%（runs 47472195947、47472205370）。只差這 32 bytes 的對照（run 47472214949，EPYC 9V74）有快有慢：call +4.0%、recursion +3.9%、method −3.9%、closure −4.5%。已還原（`e9a4768`）。
2. 指令迴圈本身：`90216bd` 把 `foreach` 入口的迭代器檢查移進 `runFast`，指令迴圈和 main 逐條相同，只差相對位址。退步還在：EPYC 7763 上 method +9.4%、generator +5.3%，Xeon 6975P 上 float +9.3%、call +8.1%（runs 47474350605、47474357692），而 arm64 的 generator 從 +0.7% 變成 +2.1%。已還原（`ac90d61`）。
3. 逐個函式比對 main 與 head 的 amd64 機器碼（忽略位址）：call、method 會執行的函式，包括指令迴圈、`push`、`retSimple`、`quickPrologue`、`quickArgs`，全部逐條相同。變了的只有 `runFast`、`arrayOverwrite`、新增的快速路徑函式，以及建 Program 時才跑的 `buildFast`、`fastCycles`。head 和 main 的差別只剩位置：快速路徑的程式碼變大，把後面的函式往後推了約 10,900 bytes。
4. 直接驗證：分支 `codex/w17-layout-probe` 的 `607e162` 是 main 加一個只在建 Program 時跑一次的函式，大小調到讓指令迴圈落在和 head 相同的 amd64 位址（`0x795ae0`），執行的每一條指令都是 main 的。它對 main 量到（runs 47476481047、47476489020、47476496050）：

| 工作量 | Xeon 6975P（兩次） | EPYC 7763 | arm64（三次） |
|---|---|---|---|
| call | +8.5%、+8.6% | +8.4% | +0.2%～+0.3% |
| method | +5.8%、+5.9% | +2.4% | −0.4%～−0.2% |
| float | +5.2%、+5.1% | −1.0% | 沒有差異 |
| closure | +2.9%、+2.8% | +7.6% | −0.4%～+0.1% |
| recursion | +2.5%、+2.3% | +4.2% | 沒有差異～+1.3% |
| arith | −4.1%、−4.3% | −9.9% | 沒有差異 |
| array_rw | +3.9%、+4.2% | +3.0% | 沒有差異～+0.4% |

只移動位置，main 自己就出現和 head 同樣大小的 call、method、float 退步（head 在 Xeon 6975P 上是 call +8.1%、method +6.2%、float +9.3%）。這些 amd64 的數字量的是指令擺放的位置，不是程式做了多少事。arm64 上位置的影響小得多，但 recursion 也會因此 +1.3%，空程式 +1.0%～+1.7%。

結論：

- 第三批在 amd64 上量到的 call、method、closure、float 退步，和只平移 main 的結果相同，不是第三批的程式碼造成的。改程式碼去抵消位置效應只會在別的 CPU、別的工作量上換一個退步（`b862aa9`、`7ffcff4`、`90216bd` 三次都是如此）。
- 之後判斷一個改動在 amd64 上是否變慢，要和「只平移位置的 main」比，或至少在兩種以上的 amd64 CPU 上方向一致才算數。
- arm64 剩下的 arith +1.1%、recursion +1.0%、generator +0.7% 也在只平移位置的對照範圍內（recursion +1.3%），沒有看到超出位置效應的退步。

### 第三批：入口檢查改成每個迴圈各自一份

**第七次獨立審查**（`1a6f402..13e63fa`：`fastOther` 與 `runFast` 裡的浮點運算）。審查者寫了 7 個程式，在 64 與 32 位元、每一個步數上限、開始時取消與每次輸出時取消下比對三種執行方式，全部相同，64 位元的輸出和固定映像的 PHP 8.5.12 逐位元組相同。兩個 P3：現有測試沒有跑到快速路徑的浮點那段，以及 `fastOther` 註解裡的堆疊大小過時。

照它的建議寫迴圈裡的浮點測試程式 `floatloop` 時，發現這個程式一次都沒進快速路徑：342 次進入全被入口檢查擋下。入口檢查的暫存器清單是整個函式一份，`run()` 在迴圈之前建陣列時把暫存器 0 當暫存用，到了迴圈裡暫存器 0 放的是外層 `foreach` 的陣列。`15f2d8e` 改成每個迴圈（`fastComponents` 的強連通分量）各自一份清單：從這個迴圈出發、到離開快速路徑之前會跑到的操作所用的位置暫存器與值暫存器，也就是被取代的合併指令原本每次都會檢查的範圍。只影響效能，PHP 看得到的行為不變。

**第八次獨立審查**（`15f2d8e`）。審查者在快速路徑裡逐個操作加斷言，確認每個會執行的操作的暫存器都在入口的清單裡、清單裡的暫存器沒有陣列或物件；22 個新程式加上全部現有測試程式、兩種寬度，0 次違反。三種執行方式在每一個步數上限與取消時機下都相同，輸出和 PHP 8.5.12 逐位元組相同。找到的問題都修在 `feaae3b`：

- P2：每個迴圈各搜一次整張圖，一個函式有 8,000 個迴圈時編譯要 5.09 秒、1,205 MB（`13e63fa` 是 119 ms、254 MB）。改成整個函式只跑一次 Tarjan（`fastTarjan`，`fastComponents` 共用），依完成順序用位元集合合併可到達的暫存器：同樣的程式 128 ms、283 MB。
- P3：出口操作的後繼原本是 0，搜尋會繞回第一個操作，清單因此變大（`chainarrays` 檢查 90 個暫存器，應是 78 個）。現在搜到出口就停。
- P3：`TestVMFastEntriesNotDeclined` 在 `floatloop` 有任何一次入口被擋下時失敗；用 overlay 換回整個函式一份清單的做法，它確實失敗。

13e63fa 對 15f2d8e（run 47481480770）：arm64 的 float −2.2%，其他工作量在 ±0.8% 以內；amd64（EPYC 7763）有正有負，幾何平均 −0.3%。

**CI 的 `-race` 逾時。** `internal/runtime` 在 `-race` 下前幾次綠燈要 356～428 秒，`15f2d8e` 有一次在慢的 runner 上超過 `go test` 預設的 10 分鐘（run 47481474938）。`d520b30` 把那一步改成 `go test -race -timeout 30m ./...`，所有測試照跑、抽樣沒有減少。

### 第三批：浮點寫在快速路徑裡的取捨

main `d27ca59` 對 `feaae3b`（run 47483469410）在 Xeon 6975P 上 arith +6.9%、float +8.7%。只平移位置的 main 在同一種 CPU 上讓 arith 快 4.1%（run 47476481047），所以 arith 這一項不是位置效應。比對 amd64 機器碼：整數運算本身逐條相同，差別在結果寫回 `storeInt` 那一段，head 多了十幾次從堆疊重新讀取變數；這是 `runFast` 的程式路徑變多之後，編譯器配置暫存器的結果。6975P 的 arith 從 `7c121dc`（浮點寫進 `runFast`）開始變慢，在那之前是 −3.2%。

三種寫法各在一個量測分支上量（都不合併）：

| 寫法 | 分支與 commit | 對 main：arm64 float／arith | 對 main：Xeon 6975P float／arith |
|---|---|---|---|
| 浮點寫在整數之後的 `numeric` 區塊（`feaae3b`） | PR 分支 | −5.2%／−0.2% | +8.7%／**+6.9%** |
| 浮點全部交給 `numericBinary` | `codex/w17-float-probe` `b6db8f5` | **+5.8%～+11.5%**／沒有差異～+0.7% | +14.4%（EPYC 9V45 +13.4%）／+1.2% |
| main 的一般路徑，不寫出浮點 | `codex/w17-float-probe2` `e1a65d6` | **+1.65%**、+1.65%／沒有差異 | +2.2%、+2.2%／+1.1%、+1.3% |
| main 的一般路徑，浮點加減乘與 `<`、`<=` 寫在它先判斷浮點的分支裡 | `codex/w17-float-probe3` `6c4de4b` | **−9.0%、−12.4%**／+0.4%、沒有差異 | −3.2%、−3.1%／**+5.0%、+4.8%** |

最後一種和 `e1a65d6` 比（run 47489135991，EPYC 9V45）：arith 沒有差異、float −5.3%；arm64 float −14.0%。它對 main 時，arm64 除了 float 以外的工作量都在 ±0.8% 以內，6975P 上 call、method、closure 也回到和 main 相差 1% 以內。

浮點只要寫進快速路徑，6975P 的 arith 就慢約 5%，換兩種位置都一樣；不寫，arm64 的 float 就比 main 慢。專案負責人選擇最後一種（2026-12-05）：arm64 的 float 快 9%～12%，Intel 的 float 快約 3%，代價是 Xeon 6975P 的 arith 慢約 5%，EPYC 9V45 的 arith 沒有差異。採用在 `aa7a520`，程式和 `6c4de4b` 相同；`floatloop` 會跑到寫出來的每一種浮點運算。

採用的程式（`6c4de4b`，run 47489143757）對 `php -n` 的比值：

| 工作量 | amd64（Xeon 6975P） | arm64 | 第二批結束時（`60083c5`，run 47386405691，amd64／arm64） |
|---|---:|---:|---|
| arith | 3.3 | 2.6 | 3.1／2.6 |
| float | 3.9 | 3.0 | 3.9／3.5 |
| concat | 7.3 | 7.4 | 7.1／7.4 |
| array_rw | 8.9 | 8.5 | 10.0／10.8 |
| array_assoc | 8.5 | 6.8 | 12.5／13.4 |
| array_foreach | 10.4 | 9.6 | 10.7／11.0 |
| call | 10.6 | 11.4 | 13.1／11.4 |
| recursion | 10.5 | 10.4 | 11.3／10.4 |
| method | 13.5 | 13.4 | 14.1／13.4 |
| closure | 12.6 | 13.8 | 14.0／13.8 |
| generator | 8.3 | 9.1 | 9.2／9.1 |

沒有一個工作量達到 0.2 倍。兩次量測的 amd64 不一定是同一種 CPU，比值可以比，絕對時間不能。

### 獨立審查

dispatch 的前兩層沒有重新嘗試：專案記憶記錄 2026-11-28 時 agy 的 Opus 額度用完、Codex 沒有符合條件的模型。兩次審查都由內建的 Opus 在全新的 context 裡做，只拿到需求與程式碼。

- **第一次**（`6fb439b..c2e7a83`：量測工具、暫存區重用、浮點合併）。沒有找到行為改變，也沒有找到從一個請求經由 pool 讀寫另一個請求的路徑。一個 P2：兩項改動當時還沒有 runner 上的前後對照，已補量。三個 P3 都修了：下限 benchmark 的註解說它計步，其實沒有；`w_float.php` 的註解還寫浮點沒有合併；表格只用兩邊的中位數判定達標，改成 Phego 最慢的一輪對 PHP 最快的一輪。採用它建議的三項測試：`floatedges` 加跑 32 位元的 profile、浮點迴圈的中途取消、讀取上一個呼叫留下的變數。
- **第二次**（`82b577c..347e2f4`：快速路徑、呼叫的開頭與引數）。審查者另寫 33 個程式，在每一個步數上限、每一次輸出時取消與 `-race` 並發下比對三種執行方式，沒有找到行為、步數、取消位置或 backtrace 的差異，也沒有對共用 `Program` 的寫入。找到的都是效能與測試，改在 `f932135`：
  - P2：入口要求所有值暫存器都是純量，`foreach` 整個迴圈把陣列放在暫存器裡，所以快速路徑在 `foreach` 裡進不去。改成只檢查快速路徑會寫或略過的暫存器（`fastRegs`），和合併指令原本逐一檢查的範圍相同。
  - P3：運算元檢查失敗離開後，會再進一次快速路徑、再試一次合併指令，才執行原始指令。`runFast` 現在回報是哪一種離開，指令迴圈直接執行原始指令。
  - P3：沒被採用的序列用到的位置暫存器不再列入入口檢查。常數專用碼的對照從每次建一個 map 改成 `switch`。
  - 測試缺口：`TestVMFastOpsMatchFastBinary` 把快速路徑的每一種運算單獨執行，在兩種寬度的整數邊界上和 `fastBinary` 比對。

- **第三次**（`347e2f4..6e6ac71`：陣列讀寫、進入規則、第二次審查的修正）。審查者另編一版把陣列直接寫入關掉的執行檔，在兩種寬度、每一個步數上限與取消下和現在的版本比對，六個程式全部相同，輸出也和 arm64 映像的 PHP 8.5.12 相同。它逐項核對了直接寫入省掉的檢查、`quickElemGet` 的候選根登記、`fastRegs` 與 `plainNext`，沒有找到問題。一個 P2 只影響效能：`fastCycles` 漏掉和整數常數比較的分支的另一條邊，修在 `e4fde08`。
- **第四次**（`e4fde08..6b535d3`：拿掉 frame 的視窗欄位）。沒有找到問題：整個套件沒有對 `regs` 做 `append` 或切到長度以外的程式，`push` 給的視窗容量剛好是暫存器加區域變數。它指出入口最後一項檢查（區域變數是否緊接在暫存器後面）沒有測試涵蓋，而分開存放的 generator frame 只靠它擋下，補了 `TestVMFastDeclinesSplitWindow`。

Codex 審查在 2026-11-30 回覆用量已達上限，照 `AGENTS.md` 由上面四次獨立審查把關。

### runner 上的前後對照

每一列是 stage9-pair 在兩種 runner 上交替 10 輪的結果，只列 benchstat 判定有差異、而且超過 1% 的工作量。

| 對照 | workflow run | amd64 | arm64 |
|---|---|---|---|
| 暫存區重用，`4707bf0` 對 `82ba8de` | 46386559547 | Xeon 6975P：空程式 −42.2%，recursion −4.9%，array_foreach **+12.2%**，array_rw +2.8%，call +1.9%，array_assoc +1.6% | 空程式 −18.5%，recursion −3.6% |
| 浮點合併，`82ba8de` 對 `c2e7a83` | 46386573786 | Xeon 8370C：float −73.2%，arith **+2.9%**，closure +2.1% | float −82.2%，generator +1.4%，arith +1.2% |
| 全部，main `6fb439b` 對 `6c9e906` | 46390161912 | EPYC 7763：float −80.2%，空程式 −31.8%，array_rw −4.7%，array_assoc −4.5%，recursion −3.2%，generator −3.0%，arith −2.2%，closure **+7.5%**，array_foreach **+5.6%**，method **+4.1%**，concat +1.4% | float −82.1%，空程式 −16.3%，recursion −2.7%，arith **+2.4%** |
| 快速路徑，`6c9e906` 對 `5d760fa` | 46396286150 | Xeon 6975P：arith −40.6%，float −31.7%，recursion **+14.2%**，generator +4.5%，call +3.9% | arith −51.6%，float −43.6%，recursion **+4.3%** |
| 全部，main `6fb439b` 對 `6d97199` | 46399811121 | EPYC 9V74：float −90.0%，array_rw −67.5%，arith −50.3%，array_foreach −41.0%，空程式 −36.0%，call −33.8%，array_assoc −33.7%，closure −16.9%，method −13.9%，recursion −6.6%，generator −4.9%，concat −3.8% | float −90.3%，array_rw −60.4%，arith −56.6%，array_foreach −38.7%，array_assoc −30.9%，空程式 −17.5%，call −13.0%，recursion −4.3%，method −4.1%，closure −2.2%，generator **+1.5%** |

main `6fb439b` 對 `6d97199`（run 46399811121）每個元素的時間與對 `php -n` 的比值：

| 工作量 | amd64 Phego ns | amd64 比值 | arm64 Phego ns | arm64 比值 | 階段九結束時的比值（amd64／arm64） |
|---|---:|---:|---:|---:|---|
| arith | 61.6 | 2.8 | 43.7 | 2.6 | 5.8／6.2 |
| float | 63.9 | 3.4 | 46.8 | 3.4 | 27.3／36.8 |
| concat | 1265.3 | 11.4 | 1330.5 | 12.4 | 11.1／12.2 |
| array_rw | 261.5 | 9.3 | 266.9 | 10.3 | 23.1／25.9 |
| array_assoc | 701.0 | 13.4 | 660.1 | 12.8 | 17.8／18.5 |
| array_foreach | 231.3 | 9.8 | 241.6 | 11.5 | 15.5／18.6 |
| call | 260.3 | 13.8 | 230.2 | 12.9 | 14.6／14.9 |
| recursion | 215.1 | 14.3 | 197.8 | 12.4 | 14.1／12.9 |
| method | 792.7 | 17.7 | 692.5 | 17.6 | 19.4／18.4 |
| closure | 473.2 | 14.6 | 415.5 | 14.6 | 15.7／14.9 |
| generator | 358.6 | 8.8 | 337.9 | 9.3 | 7.9／9.1 |

沒有一個工作量達到 0.2 倍。空程式一次執行是 4,259 與 4,200 ns。兩次量測的 amd64 runner 是不同的 CPU，比值可以比，絕對時間不能。

**量到的退步與處理。**

- 浮點合併讓 arith 在 arm64 慢 1.2%～2.4%（前三列）。快速路徑之後 arith 整體快 50% 以上，這一項不再看得出來。
- 前三次量測裡 amd64 每次變慢的工作量都不同（array_foreach、closure、method），三次是三種 CPU。到 `6d97199` 這些工作量在兩種 runner 上都比 main 快，沒有再出現。原因沒有查，推測是程式碼位置，沒有看機器碼確認。
- 快速路徑第一版讓 recursion 慢 14.2% 與 4.3%：`fib` 沒有迴圈，每個合併指令每次呼叫只跑一次，進入快速路徑的檢查比省下的貴。改成只在迴圈裡面進入（`6d97199`）之後，recursion 比 main 快 6.6% 與 4.3%。
- 同一次量測裡，手寫 bytecode 的 `VMDispatch` 在 arm64 慢 3%～10%。到 `6d97199` benchstat 不再判定它們有差異。
- generator 在不同的 amd64 CPU 上起伏很大，查了四輪：
  - `f932135` 對 main（run 46403404174，Xeon 6975P）：generator +4.1%，`VMGenerators` +1.4%～+4.0%。前一次 `6d97199` 在 EPYC 9V74 是 −4.9%。
  - 假設一：generator 的迴圈每圈被 `yield` 打斷，每圈都付一次快速路徑的入口檢查。改成只在整圈都留在快速路徑裡的迴圈進入（`6e6ac71`，`fastCycles`）。結果 generator 在 EPYC 9V45 反而是 +13.6%（run 46413377462），所以入口檢查不是原因。這條規則留著：它讓沒有整圈迴圈的函式完全照改動前執行。獨立審查發現它漏掉和整數常數比較的分支的另一條邊，修在 `e4fde08`。
  - 假設二：指令迴圈的 `switch` 多了四個 case，改變了它的形狀。把四個 case 移到 `default`（`b862aa9`）之後兩種 runner 都更慢（run 46417293933，amd64 closure +8.8%、call +2.2%），已還原。
  - 假設三：快速路徑讓每次 `push` 多寫 frame 的一個欄位。改成暫存器的 slice 保留整段視窗的容量、快速路徑自己切出來（`6b535d3`），`push` 寫的東西和 main 相同。同樣在 EPYC 9V45 上，generator 從 +13.6% 變成沒有差異（run 46421867974）。
- **`6b535d3` 對 main 還剩的退步**（run 46421867974）：arm64 上 closure +0.7%、generator +0.2%、`VMGenerators/send` +0.9%、`yieldfrom` +0.6%；amd64（EPYC 9V45）上 concat +1.9%（p=0.043）與 `VMFrames/arith` +2.4%。其餘工作量在兩種 runner 上都比 main 快 2.7%～90.1%。這幾項都不到 1%～2.5%，原因沒有查到。




`TestW17PHP8512Programs` 把 `tests/vm/w17/cases` 的 90 個程式交給 Phego 執行，和固定映像中 PHP 8.5.12 的輸出、錯誤文字與退出碼逐位元組比對。每個程式跑三種錯誤模式（只顯示、只記錄、兩者都開），三個 profile 各 270 項。

| profile | 相同 | 回報不支援 | 不同 |
|---|---|---|---|
| 64 位元 arm64 | 261 | 9 | 0 |
| 64 位元 amd64 | 261 | 9 | 0 |
| 32 位元 386 | 261 | 9 | 0 |

回報不支援的 9 項是三個程式各三種模式：`compound_assign.php` 第 61 行與 `compound_assign_undefined.php` 第 34 行對陣列元素做複合指定，`isset_unset.php` 第 22 行做巢狀的 `unset`。它們留在分母裡，等之後的階段補上。

### 第四批：迴圈裡的葉函式呼叫進入快速路徑

REQ-001、REQ-025、REQ-026。T-029～T-032 維持 `not_run`。

**做法。** `$s = add($s, $i)` 這樣一次呼叫，原本要經過約 21 次指令分派：呼叫端的 Load、Push、Call，被呼叫端的開頭、本體、Return，再加上 Store。而且每圈都在 Call 離開快速路徑，迴圈的其他部分也跟著回到一般路徑。

第四批把「葉函式」的呼叫做成快速路徑裡的一個操作 `fCall`（`internal/runtime/vm_leaf.go`）。葉函式是指加速後的程式碼只有開頭（Locals 與參數的 Store）、寫進暫存器的數字運算與比較，以及一個 Return（可以先經過一次 Load）的函式。`leafOf` 在建 Program 時判斷，並且一次決定本體每個運算元在那個時間點讀的是哪個引數（呼叫端的變數）或哪個暫存值，途中照每條指令的 kill 把暫存器標成已失效。`fastCallLeaf` 執行時直接讀呼叫端的變數，最多四個暫存值放在 Go 的堆疊上，不建 frame、不複製引數，也不用事後清理。

這樣的本體只要拿到的都是純量，PHP 程式能觀察到的就只有它的結果：它不發警告、不丟例外、不跑解構子、不寫呼叫端的變數，也不檢查取消。其他每一種情況都在改動任何東西之前退回一般的呼叫：

| 一般呼叫會做、而 fCall 要保持一致的事 | fCall 的做法 |
|---|---|
| 步數 | 呼叫端的 Load、Push、Call 與被呼叫端的每一條指令都計入 `op.n`。`runFast` 的步數檢查不會落在中間，這是快速路徑既有的規則 |
| frame 層數與呼叫次數上限 | 和 `push` 用同樣的條件判斷，超過就走一般呼叫，由它用同樣的訊息失敗。成功時和 `push` 一樣 `x.calls++` |
| 取消 | Call 在進入 frame 後檢查、Return 在離開後檢查。fCall 改動任何東西之前先看 context，已取消就走一般呼叫，在 Call 的檢查點看到。呼叫進行中的幾奈秒內到達的取消，會在下一個檢查點看到，等同於在 Return 的檢查之後到達。呼叫本身不輸出、不呼叫宿主程式碼，不可能觸發取消 |
| 停止、待處理的呼叫、進入資訊 | `s.stopped()`、`s.entering`、`s.into`、`s.calls` 任何一項不是空的，就走一般呼叫 |
| `static::` | `push` 為被呼叫端設定 called scope，返回時還原成呼叫端的。fCall 保留呼叫端的 |
| 引數 | undefined 的引數在 Load 時要警告，陣列與物件要被參數持有，所以都走一般呼叫。參考、字串、null、bool 照一般呼叫的轉換規則，運算元不是兩個數字就由 `numericBinary` 退回 |
| 運算 | 溢位、除以零、`% -1`、32 位元寬度超出範圍，全部走一般呼叫 |
| 呼叫端的目的暫存器 | 原本放著陣列或物件就走一般呼叫，由它釋放舊值 |

**沒有移動或拿掉任何安全檢查。** frame 層數、呼叫次數、取消與停止的判斷都在 fCall 的開頭照 `push` 與 Call 的順序做一次，判斷不成立就整個交給一般呼叫，所以一般呼叫的每一項檢查都還在原位。`TestVMLeafCallGuards` 對每個退回條件單獨呼叫 `fastCallLeaf`，確認它拒絕、而且拒絕後視窗、步數、呼叫次數都沒變。

**驗證。**

- `TestVMLeafCallsMatchPlain`：快速路徑、`unchained`、`unquickened` 三種執行方式，在 64 與 32 位元下、每一個步數上限（長程式抽 700 個）與已取消的 context 下逐位元組比對。
- `TestVMLeafCallLimits`：frame 上限 1～5 乘以 38 種呼叫次數上限。`TestVMLeafCallsCancelledMidRun`：每次輸出時取消。`TestVMLeafShapes` 固定測試程式裡哪些函式是葉函式。
- `leafcalls`、`leafedges`、`leafloop` 三個程式在 amd64 與 arm64 的固定映像中和 PHP 8.5.12 逐位元組相同。
- 每個退回條件都做了突變測試。拿掉後測試會失敗的有：停止、進入資訊、`into`、層數、呼叫次數、`x.calls++`、待處理呼叫、取消、目的暫存器、undefined 引數、陣列引數、三種溢位、32 位元範圍。仍會通過的有三項，都是編譯器產生不出來的形狀：被 kill 的暫存器不再當成有值、`into.this`、`% -1`（Go 與 PHP 的結果都是 0）。

**獨立審查。** Codex 的審查額度仍然用完，所以改由 Opus 在全新的 context 裡審查 `0b7610c`，只拿到需求和程式碼。它另外寫了 25 個對照程式，在兩種寬度下比對了每一個步數上限、層數 1～4 乘以呼叫次數 1～40，以及已取消的 context，全部一致，沒有找到行為差異。它找到的問題都修在 `c9f90f0`：

- 中高：undefined 與陣列引數的檢查沒有測試守住。原本的程式碼是對的，但只要函式本體會用到那個引數，運算失敗本身就會退回，所以拿掉檢查測試也不會失敗。新增的 `pass` 系列程式會回傳一個本體沒讀過的引數，現在拿掉任何一項檢查，測試都會失敗。
- 中：Return 經過 Load 的路徑一次都沒被測試跑到。`pass` 也補上了這一條。
- 低：停止只看 `x.stop.kind`，改成和 `fastArraySet` 一樣用 `s.stopped()`。被 kill 的參數暫存器現在也不再當成有值。
- 成本更低的做法：原本要把引數複製到值堆疊頂端的暫存視窗、事後再清掉，審查者建議改成建 Program 時就決定每個運算元讀哪裡。採用之後，call 在 Xeon 6975P 再快 14.5%，arm64 再快 12.6%（run 47521601245）。

**量到的退步與處理。** 照第三批定下的規則，amd64 的退步要和「只平移位置的 main」比，或至少在兩種 amd64 CPU 上方向一致才算數。

1. recursion、method、closure、generator 都不會呼叫 fCall，卻在 EPYC 7763 上分別 +11.0%、+7.3%、+8.4%、+4.7%（run 47523698059），recursion 在 Xeon 6975P 上 +3.1%，在 arm64 三次都是 +0.6%～+0.7%。三種 CPU 方向一致，所以要查。
2. 第一個差別是 `vmFunction` 多了 32 bytes 的欄位，`push` 讀的 `required`、`nelems`、`typed`、`captures` 都往後移了。先把欄位搬到最後（`dc3f1d3`），再把葉函式的資料整個搬到 `Program`（`bfa2fa8`），用函式編號與 `op.k` 查表，`vmFunction` 就和 main 一樣大。
3. 比對 amd64 機器碼（忽略位址）：這些工作量會執行的 `loop`、`push`、`retSimple` 和 main 逐條相同，剩下的差別只有位置。分支 `codex/w17-leafpos-probe` 的 `8229fc6` 是 main 加上依架構調整大小的填充函式，讓 `push`、`runFast`、`loop` 在 amd64 與 arm64 上都落在和 `bfa2fa8` 相同的位址。它對 main 在 arm64 上量到 float +1.7%、array_rw +1.5%、array_foreach +1.4%、generator +0.9%、recursion +0.35%（run 47526170377）。`bfa2fa8` 對它在 arm64 上，call 以外的差異都不超過 0.44%（run 47526179724）。也就是說，這些工作量的退步是位置效應。
4. 唯一超出位置效應的是 amd64 的 array_rw：EPYC 9V74 對 main +6.5%，EPYC 9V45 對探測分支 +6.3%。原因是 fCall 成為 `fastOther` switch 的一個 case 之後，編譯器重排了 switch，fArraySet 與 fElemGet 的呼叫從直接往下走的路徑被移到跳轉目標。`4e8ba50` 改在 switch 之後才判斷 fCall，交給 `fastCall` 處理，switch 的機器碼在 amd64 與 arm64 上都和 main 相同。

採用的 `4e8ba50` 對 main 跑了兩次（runs 47528395934、47528407991，兩次都是 Xeon 6975P）：

| 工作量 | Xeon 6975P | arm64 |
|---|---|---|
| call | −59.7%、−59.8% | −66.5%、−66.4% |
| array_assoc | 沒有差異 | −1.6%、−1.5% |
| arith | −1.1%、−1.2% | +0.1%、沒有差異 |
| concat | −1.2%、−1.1% | +0.4%、+0.5% |
| float | +1.9%、+2.0% | +1.6%、+1.5% |
| array_rw | +2.2%、+1.8% | 沒有差異、+0.8% |
| generator | −0.7%、−0.5% | +0.4%、+0.7% |
| recursion、method、closure | −0.8%～+0.7% | −0.3%～沒有差異 |

float 與 array_rw 會執行的 `runFast`、`fastArraySet`、`fastElemGet`、`numericBinary`、`arrayOverwrite`、`loop`、`push`，機器碼都和 main 逐條相同。`fastOther` 只在 switch 沒命中的路徑多一次比較。剩下的 +1.5%～+2.2% 落在探測分支量到的位置效應範圍內（arm64 float +1.7%、array_rw +1.5%），所以沒有再改程式碼去抵消。

**沒有採用與還沒做的。**

- 第一版的暫存視窗（`0b7610c`）：被成本更低、也更快的靜態解析取代。
- 寫進變數再回傳的 Store（例如 `$c = $a + $b; return $c;`）仍然不算葉函式，工作量都用不到，留到之後有工作量需要時再做。本體裡沒被 kill 的 Const（例如 `return $a * 2;`）在 `b794109` 加入了，見下面的第二次獨立審查。
- 會呼叫自己的 recursion、寫屬性的 method，以及有捕獲變數的 closure，都不是葉函式，比值沒有變。

**第二次獨立審查與「每次都退回」的迴圈。** 第二位審查者在全新的 context 裡審查 `efaaeec..4e8ba50`，用 3,600 個隨機產生的函式（612 個成為葉函式）在兩種寬度、約 400 個步數上限下和 `unquickened` 比對，加上突變測試與 8 個 goroutine 共用同一個 Program 的 `-race`，沒有找到行為差異。它找到一個效能退步：迴圈裡的葉函式如果每次都退回一般呼叫（例如拿字串比較），第四批之前這種迴圈在 Call 就離開快速路徑，現在每圈都進入、檢查、退回，再照一般方式呼叫。新增的 `BenchmarkVMLeafCalls`（taken、declined、sometimes 三種，加入 stage9-pair）量到的過程：

1. `b794109`：同一次執行裡，某個 fCall 連續 8 次退回、每次相隔不超過 4,096 步，就把它關掉，讓經過它的迴圈入口全部拒絕。declined 仍然 +12.6%（Xeon 6973P）、+9.7%（arm64）（run 47533387746）。原因是入口全部拒絕之後，`$c = $c + $i`、`$i++` 也失去了快速路徑。
2. 探測（本機 M3，交錯執行）找到真正的成本：鏈在 fCall 因運算元檢查離開後，迴圈跑的是入口位置的一般指令（未合併的 Load、Push、Call），第四批之前那裡跑的是合併過的呼叫。暫時改成跑合併的呼叫，declined 就回到 main 的水準。
3. `043cef7`：關掉的判斷移進 `fastCall`，關掉的 fCall 只是讓鏈在那裡結束，和第四批之前 Call 結束鏈一樣，其他操作保留快速路徑，`runFast` 回到和 main 相同的機器碼（size 5497、locals 0xf0）。`buildFast` 在 fCall 的入口標記 `vmInstr.c`，鏈在那裡離開時，迴圈改跑 `quickBase` 的合併呼叫（`vmFrame.plainAt`）。那個呼叫和 `unchained` 執行的是同一條指令，fCall 失敗的檢查不是它的檢查，所以行為不變。`loop` 多 106 bytes，locals 不變。
4. `2cfe7b7`：sometimes 原本的條件運算式讓計時的迴圈沒有任何快速路徑入口，量到的是同一份程式碼。改成先填好陣列再讀，2,000 次呼叫退回 5 次，fCall 保持開著。

`2cfe7b7` 對 main（run 47538315385，Xeon 6975P／arm64）：taken −58.8%／−66.6%，declined +1.5%／−1.6%，sometimes −26.4%／−34.0%，call 工作量 −59.8%／−66.5%。declined 在 `043cef7` 的 Xeon 6975P 上也是 +1.5%（run 47536243450）。這兩個 +1.5% 只出現在 amd64，arm64 方向相反；同一次量測裡 float 執行的 `runFast`、`numericBinary` 和 main 逐條相同，卻在 Xeon 6975P 上 +3.8%、arm64 上 +1.4%，arm64 的數字和探測分支量到的位置效應（+1.7%）一致，所以判斷為位置效應，沒有再改程式碼去抵消。

這一輪也採用了審查者另一個成本為零的建議：`leafOf` 接受本體裡沒被 kill 的 Const 當常數運算元，`return $a * 2;` 成為葉函式（`TestVMLeafShapes` 的 `twice`）。用審查者的模糊測試重跑，832 個函式成為葉函式（304 個有常數運算元），全部一致。其他發現：`f.required > f.params` 永遠不成立（預設值的函式是因為 RecvDefault 結束開頭而被排除）；`currentCalledScope` 的還原、`into` 除了 `internal` 以外的欄位、`% -1` 三個突變存活，都是不可觀察或編譯器產生不出來的形狀；之後支援 `#[\Deprecated]` 時 `leafOf` 要排除帶這個屬性的函式。

**和 PHP 的比值（`4e8ba50`，run 47528407991，Phego／`php -n`）：**

| 工作量 | amd64（Xeon 6975P） | arm64 | 第三批（`6c4de4b`）amd64／arm64 |
|---|---:|---:|---|
| arith | 3.3 | 2.6 | 3.3／2.6 |
| float | 4.0 | 3.1 | 3.9／3.0 |
| concat | 7.1 | 7.4 | 7.3／7.4 |
| array_rw | 9.2 | 8.3 | 8.9／8.5 |
| array_assoc | 8.5 | 6.7 | 8.5／6.8 |
| array_foreach | 10.4 | 9.3 | 10.4／9.6 |
| call | 4.2 | 3.8 | 10.6／11.4 |
| recursion | 10.3 | 10.4 | 10.5／10.4 |
| method | 13.4 | 13.4 | 13.5／13.4 |
| closure | 12.5 | 13.8 | 12.6／13.8 |
| generator | 8.3 | 9.2 | 8.3／9.1 |

還是 0/11 達標。空程式一次執行是 2,262 ns（amd64）與 4,104 ns（arm64），PHP 是 6 ns 與 11 ns。

合併的 head（`2cfe7b7`，run 47538315385，amd64 這次分到 EPYC 9V74，所以和上表的 Xeon 6975P 不能直接比）：arith 2.6／2.6、float 3.1／3.1、concat 7.1／7.4、array_rw 8.1／8.2、array_assoc 7.9／6.7、array_foreach 9.2／9.3、call 4.6／3.8、recursion 12.6／10.2、method 14.5／13.3、closure 13.8／13.8、generator 9.5／9.2（amd64／arm64）。還是 0/11 達標。空程式 2,994 ns 與 4,115 ns，PHP 7 ns 與 11 ns。

### 第五批：只算整數的函式整棵呼叫樹不建 frame

REQ-001、REQ-025、REQ-026。T-029～T-032 維持 `not_run`。

**為什麼。** recursion 的 `fib(17)` 一次執行要呼叫 5,167 次，每次都經過 `push`、引數視窗、開頭的 Store、`retSimple`，本體的每條指令都在裝箱的值上分派。fib 沒有迴圈，第三、四批的快速路徑完全碰不到它，每一次呼叫都付完整的 frame 成本。

**做法（`internal/runtime/vm_intfn.go`）。**

- `intFnsOf` 在建 Program 時，用型別分析找出「整數函式」：本體只在暫存器與變數間搬整數或布林、做整數算術與比較、分支，以及用整數引數呼叫其他整數函式。分析對每條可到達的指令證明它讀的每個暫存器與變數，在每條路徑上都已寫過、而且一定是整數（比較寫進的則是布林）。互相呼叫的函式用不動點求回傳型別。
- 這樣的本體拿到整數引數時，PHP 程式能觀察到的只有它的回傳值：不寫呼叫端的變數、不讀全域、不警告（可能未定義的讀取被分析拒絕）、不丟例外（溢位與除以零在執行期退回）、不跑解構子（不持有陣列、物件或字串）。
- 一般的 Call 遇到整數函式、引數又都是整數時，`callInt` 交給 `runInt`：在自己的 int64 堆疊上逐條執行格式的指令，不建 frame、不裝箱。整棵呼叫樹要嘛跑完、一次寫回結果、步數與呼叫次數，要嘛退回、什麼都不留，由一般路徑從那個 Call 重跑同一個純本體。重跑看不出來，因為純本體只依賴引數。
- `intFuse` 把常見的指令序列合成一個操作，步數照原本的條數計：`[Load|Const] Binary [Branch|Return]`、`Load Return`、`Push… Call`、`[Load|Const] Binary Push… Call`，以及開頭。被呼叫端的開頭如果只是 Locals 加上依序、而且會 kill 參數暫存器的 Store，合併的呼叫直接把引數寫進被呼叫端的變數，並計入開頭的步數。
- 第一個堆疊借用每次執行重用的 `vmScratch`（64 格），歸還時跟其他暫存區一起清成零。不夠才另外配置，之後同一次執行重用。

**一般呼叫會做、而 `runInt` 要保持一致的事：**

| 一般呼叫的行為 | `runInt` 的做法 |
|---|---|
| 步數 | 每條指令計一步。合併的操作可能讓步數越過檢查點，檢查因此晚幾條才做：超過上限一定退回，一般路徑停在正確的步數；晚幾條純指令才看到的取消也觀察不到。永遠不返回的本體也是靠這個檢查結束 |
| frame 層數與呼叫次數 | 每次呼叫在進入前照 `push` 的條件檢查，會失敗就退回，一般路徑在同一個呼叫以同樣的訊息失敗 |
| 取消 | 迴圈會檢查的地方（Call 進入後、Return 離開後、往回的 Branch 與 Jump、Checkpoint、每 `vmPollInterval` 步）`runInt` 都看一次，已取消就退回，一般路徑在外層 Call 的檢查點看到。所以取消只會在同一點或更早被看到，不會更晚，也不會漏掉 |
| `static::` | 結果和一般返回後一樣是呼叫端的 |
| 溢位、除以零、32 位元超出 int32、`-PHP_INT_MIN`、非整數引數、引數個數不對、目的暫存器放著陣列或物件 | 全部退回 |
| 停止、待處理的呼叫、進入資訊 | 有任何一項就不進入 |

同一個函式在一次執行裡連續退回 8 次（`intStreak`），這次執行就不再嘗試它，避免深層溢位讓每一層都試一次再重跑。計數放在該次執行的 `vmState`。

**沒有移動或拿掉任何安全檢查。** 步數、層數、呼叫次數與取消在 `runInt` 裡都檢查，條件不成立就整次退回，一般路徑的每一項檢查都還在原位。

**驗證。**

- `TestVMIntFnsMatchPlain`：十一支測試程式，在預設、`unchained`、`unquickened`、逐條執行（`intVariant(p, true)`）、合併但不跳過開頭（`intVariant(p, false)`）五種方式下，64 與 32 位元、抽樣的步數上限與已取消的 context 逐位元組比對，並確認 `runInt` 在其中有完成也有退回。
- `TestVMIntFnStepsEvery`：fib 在每一個步數上限下比對。`TestVMIntFnStepLimitEndsLoop`：永遠不返回的整數函式在步數上限下停在同一步。`TestVMIntFnLimits`：層數 1～40 乘以呼叫次數 1～3,000。`TestVMIntFnCancelledMidRun`：每次輸出時取消。`TestVMIntFnCallGuards`：直接呼叫 `callInt`，逐一確認每個退回條件拒絕、而且拒絕後暫存器、引數、步數與呼叫次數都沒變。`TestVMIntFnShapes` 固定哪些函式是整數函式。
- 十一支測試程式在 amd64、arm64 與 i386（32 位元，`i386/php@sha256:07e835…`）三個固定映像中和 PHP 8.5.12 逐位元組相同（只有一支的警告訊息裡檔名不同，換成同一個路徑後相同）。
- 突變測試 26 項。第一輪 14 項存活，補上上面的測試後只剩 6 項，都是觀察不到或編譯器產生不出來的形狀：開頭的 Store、合併的 Branch 與吸收的 Load／Const 一定會被 kill（三項）；外層 Call 進入後與 Return 離開後的兩個取消檢查互相涵蓋，單獨拿掉一個，另一個仍會退回；可能未定義的變數在編譯時就成為帶警告的 Load，分析先拒絕了它；`currentCalledScope` 進入時就等於呼叫端的。第一輪的另一項「跨越檢查點時逐條執行」確認是多餘的，已經拿掉。

**量到的退步與處理。** 第一版（`d8f0a84`，run 47604558389）的 empty 在 EPYC 7763 上 +24.3%、arm64 +10.4%，每次執行多一次 2 KB 的配置。原因是 `empty.php` 的 `run()` 本身就是整數函式，每次都為它配置 256 格的堆疊。`28169dc` 改成先借用 `vmScratch`，empty 回到 main 的 12 次配置，runner 上 EPYC 7763 沒有差異、arm64 +0.34%。

`28169dc` 對 main（run 47608730785，amd64 為 EPYC 7763）：

| 工作量 | amd64 | arm64 |
|---|---|---|
| recursion | −74.4% | −77.6% |
| array_rw | −5.6% | +1.3% |
| method | +4.8% | +0.4% |
| generator | −4.4% | +1.1% |
| empty | 沒有差異 | +0.3% |
| 其他 | −1.8%～+0.5% | −0.6%～+0.8% |

method 不會呼叫整數函式（它是方法，而且寫屬性），+4.8% 只出現在 EPYC 7763，arm64 只有 +0.4%，照第三批的規則判斷為位置效應。

**獨立審查。** Codex 的審查額度仍然用完，所以改由 Opus 在全新的 context 裡審查 `2ec31fe..28169dc`，只拿到需求和程式碼。它的差異模糊測試產生 2,000 個種子、兩種寬度、共 9,221 個整數函式（互相遞迴、迴圈、分支、所有支援的運算、邊界常數、混合型別與未定義讀取），在約 400 個步數上限與 9 組層數／呼叫次數上限下和 `unquickened` 比對，加上 generator、closure、`static::`、繼承的靜態方法、try/finally 裡的 DivisionByZeroError、具名引數與展開、目的變數原本是物件等針對性情境，全部一致，沒有找到 PHP 看得到的差異。它找到的四個問題都修了，每項都有修正前會失敗的回歸測試：

1. 中高：拒絕後重跑的工作量會隨遞迴深度平方成長。被拒絕的 `runInt` 做過的步數不計入 `s.steps`，一般路徑重跑時每一層的 Call 又會再試一次；中間只要有同一個函式的成功呼叫，連續拒絕的計數就歸零。審查者的程式在深度 1,000 時比一般路徑慢 91 倍，步數上限也擋不住實際的 CPU 用量。修法是每次執行記下被丟掉的步數（`intWaste`），超過已執行的步數加上 `intWasteFloor`（65,536）就整次執行不再試 `runInt`，所以總工作量最多約為一般路徑的兩倍，和深度無關。`TestVMIntFnNestedRefusalsBounded`：修正前拒絕 1,001 次、耗時 10.9 秒，修正後 0.15 秒，輸出與步數和一般路徑相同。
2. 中：`intFnsOf` 的不動點每一輪重新分析所有候選函式，一條 n 個函式的呼叫鏈要跑 n 輪，4,000 個函式要 7.9 秒，而且建 Program 時沒有 context 可以中斷。改成工作清單：某個函式的回傳型別或候選資格改變時，只重新分析呼叫它的函式。`TestVMIntFnAnalysisLinear`：3,000 個函式的鏈從 9,003,000 次分析降到不超過 12,000 次。
3. 低：`intCandidate` 讀的 `memberFunc` 要到 `decodeClasses` 才寫入，`intFnsOf` 卻在它之前執行，所以靜態方法會被編成整數函式。方法只會經由 CallPending 呼叫、到不了 `callInt`，行為沒有差異，但條件形同虛設。`intFnsOf` 移到 `decodeClasses` 之後，`TestVMIntFnNotMethods` 固定方法不是整數函式。
4. 低（只影響測試）：`intVariant` 遇到沒有整數函式的程式會越界，改成直接回傳原程式。

審查的修正（`d379c84`）對 main（run 47612001563，amd64 這次分到 Xeon 6975P）：recursion −71.7%／−77.3%，call −2.7%／−0.9%，closure −2.0%／−1.5%，array_foreach +1.6%／沒有差異，其他 −0.8%～+0.4%，empty 兩邊都沒有差異（amd64／arm64）。`intWaste` 的檢查沒有讓 recursion 變慢。

**和 PHP 的比值（`d379c84`，run 47612001563，Phego／`php -n`，amd64 為 Xeon 6975P）：**

| 工作量 | amd64 | arm64 | 第四批（`4e8ba50`）amd64／arm64 |
|---|---:|---:|---|
| arith | 3.3 | 2.6 | 3.3／2.6 |
| float | 4.1 | 3.1 | 4.0／3.1 |
| concat | 7.1 | 7.5 | 7.1／7.4 |
| array_rw | 9.0 | 8.3 | 9.2／8.3 |
| array_assoc | 8.5 | 6.7 | 8.5／6.7 |
| array_foreach | 10.5 | 9.4 | 10.4／9.3 |
| call | 4.1 | 3.7 | 4.2／3.8 |
| recursion | 3.0 | 2.3 | 10.3／10.4 |
| method | 13.7 | 13.4 | 13.4／13.4 |
| closure | 12.5 | 13.9 | 12.5／13.8 |
| generator | 8.3 | 9.2 | 8.3／9.2 |

還是 0/11 達標。空程式一次執行是 2,334 ns（amd64）與 4,096 ns（arm64），PHP 是 6 ns 與 11 ns。recursion 在 amd64 約 29 ns/elem，同一台機器上「只做分派的理想直譯器」是 5.9 ns、Go 原生是 1.2 ns，0.2 倍的目標是 2.0 ns。

**沒有採用與還沒做的。**

- 整數函式只接受整數與布林。浮點、字串、陣列、物件、方法、closure 與 generator 都還是一般呼叫，method 與 closure 的比值沒有變。
- 審查者建議的擴大範圍還沒做：`$i++`／`$i--`（作用在位置上的 IncDec）與 `<<`、`>>` 目前會讓整個函式失格。工作量都用不到，之後有工作量需要時再加。測試掛鉤 `intRefused`、`intTaken` 每次呼叫讀一次全域變數，影響很小，保留。
- `runInt` 仍是逐條（或合併後）解譯，每次呼叫還要壓一個 `intFrame`。要再往下，下一步是把整數函式編成更大的合併操作或暫存器配置，或是處理一般呼叫路徑本身（`push`、`retSimple`、`callPending`）。

### 第六批：closure 與方法的葉呼叫、`$c->n` 進入快速路徑

REQ-001、REQ-025、REQ-026。T-029～T-032 維持 `not_run`。

**為什麼。** 第五批之後，method（13.7／13.4 倍）與 closure（12.5／13.9 倍）是最慢的兩個工作量，第四、五批都沒碰到它們。closure 的迴圈每圈經過 InitMethod、Push、CallPending；method 的迴圈還多一個 `$c->n` 的屬性讀取，它不是快速路徑的操作，整個迴圈因此形成不了鏈。

**做法（`internal/runtime/vm_leaf.go`、`vm_fast.go`）。**

- **closure 葉呼叫。** 葉函式分析接受以值捕捉的 closure：捕捉的變數當成額外的唯讀運算元。`$f(...)` 的呼叫點，如果 `$f` 在同一個函式裡由同一個 closure 宣告建立，就和第四批的 fCall 一樣直接在快速路徑裡算完。進入前確認 `$f` 仍是那個 closure 的物件、沒綁 `$this`、捕捉的值都是純量，以及第四批的層數、呼叫次數、停止與取消檢查；不成立就交給一般呼叫。成功時照一般路徑的做法把 closure 物件記為可能的循環根一次。找「同一個函式裡建立的 closure」每個函式只掃一次，不隨呼叫點數量平方成長。
- **方法葉呼叫。** 非靜態方法的本體只做算術、比較，以及讀寫 `$this` 上已宣告的屬性時，也算葉函式。`$o->m($i)` 先要命中方法呼叫的 inline cache（同一個類別、同一個 scope、不是 abstract 或 native、本體長度與建置時一致），本體裡每個屬性都要命中屬性的 inline cache（不是 readonly、不是有型別的屬性、物件不是 lazy、heap 沒關閉）。屬性寫入先暫存，整個本體成功後才一次寫回，所以中途任何一項退回時什麼都沒寫。
- **`$c->n` 進入快速路徑（fPropGet）。** 和既有的 `$this->x` 讀取用同一組檢查。
- **丟棄回傳值併入呼叫。** `$c->add($i);` 這種丟掉結果的陳述式，Drop 併進葉呼叫。
- **具名函式的 fCall 保留 main 的本體。** 第一版為了和 closure 共用程式，把具名函式的葉呼叫拆成兩個不內聯的函式，arm64 上的 call 因此慢 7.9%（run 47620150138）。`3d4a074` 把具名函式的路徑還原成 main 的內聯本體，只在最前面多一行把 closure 分出去。

**一般呼叫會做、而葉呼叫要保持一致的事**，沿用第四批的表。新增的是：

| 一般呼叫的行為 | 葉呼叫的做法 |
|---|---|
| `$f` 改指向別的值、綁了 `$this`、捕捉陣列、物件或參照 | 退回 |
| 方法換了類別或 scope、被覆寫成不同長度、是靜態、abstract 或 native | inline cache 不命中，退回 |
| `__get`、`__set`、`__call`、未初始化或被 unset 的屬性、有型別或 readonly 的屬性、參照屬性 | 屬性 inline cache 不命中，退回 |
| 屬性寫入後才溢位 | 寫入是暫存的，退回時沒有寫回 |
| 物件成為可能的循環根 | 成功時記一次，和一般路徑相同 |
| 具名引數、未知的引數名稱 | 不形成葉呼叫，一般路徑照 PHP 拋出 |

**沒有移動或拿掉任何安全檢查。** 葉呼叫在改動任何狀態之前做完第四批的所有檢查和上表的條件，不成立就整個交給一般呼叫，一般路徑的檢查都還在原位。

**獨立審查找到的退步與修正。** Codex 的額度仍然用完，由 Opus 在全新的 context 裡審查 `2380052..040c7c3`，只拿到需求和程式碼。它的 29 個固定程式與 3,000 個隨機程式在每個步數上限、層數 1～5 乘以呼叫次數 1～200、已取消的 context 下，以 quick 與 unchained 和 `unquickened` 比對，64 與 32 位元都一致，也沒有找到 PHP 看得到的差異。它找到一個效能退步：fPropGet 與 fCall 讓原本形成不了鏈的迴圈第一次有了鏈，如果環上有一個操作每圈都會拒絕（屬性裝陣列或物件、多型呼叫、動態屬性、`foreach` 的元素是物件），每圈就多付一次進鏈和退回的成本。本機量到慢 6%～11%。

- 第一版的關閉開關在入口就退出，讓每條指令進出 `runFast` 一次，本機反而慢 7%～20%，沒有採用。
- 採用的 `0b3eba5`：一次執行裡，某個環的入口連續 8 次（`leafStreak`）在跑了不到 `fastMinRun`（8）步時就離開，而且每次相隔不超過 `leafGap` 步，就關掉這個環。關掉之後，這次執行改用函式程式碼的一份副本（`fastOffCode`），那個環的入口換回一般的 quickened 指令，迴圈就像 main 一樣完全不進鏈。副本與計數都放在這次執行的 `vmState`，請求之間不共用；generator 的 frame 一律用共用的程式碼，副本不會跑出這次執行。
- frame 記住自己要跑的程式碼，返回時不用再查。`84799e3` 多加了一個欄位，`push` 每次多存三個字，arm64 上的 fib 與 recursion 慢 0.3%～1.2%；`a2316b1` 改成沿用原本放一般程式碼的欄位（`vmFrame.run`），需要一般指令的少數退回路徑改讀 `fn.code`，`push` 存的量回到和 main 相同。

`BenchmarkVMChainRefusals` 收了審查者的九種退步形狀，放進 stage9-pair 的前後對照。

**驗證。**

- `TestVMLeafClosuresMatchPlain`、`TestVMLeafMethodsMatchPlain`、`TestVMChainOffMatchesPlain`：在預設、`unchained`、`unquickened` 三種方式下，64 與 32 位元、每個步數上限、層數與呼叫次數上限、已取消的 context 逐位元組比對。`TestVMLeafClosureTaken`、`TestVMLeafMethodTaken`、`TestVMChainTurnsOff` 確認葉呼叫真的發生、該關的環真的被關、一直留在快速路徑的環不會被誤關。`TestVMLeafClosureShapes`、`TestVMLeafMethodShapes` 固定哪些函式是葉函式。
- `TestVMLeafClosureGuards`、`TestVMLeafMethodGuards`、`TestVMPropGetGuards`：跑完程式後留下 vmState，一次翻轉一個條件直接呼叫葉路徑，拒絕時什麼都不變，成功時結果、屬性寫入一次、循環根記錄都正確。
- closure、方法與關閉開關的測試程式（共 16 支）在 arm64、amd64 與 i386（32 位元）三個固定映像中和 PHP 8.5.12 逐位元組相同。
- 突變測試：closure 22 項、方法與 fPropGet 27 項。補了「迴圈裡的指定斷了鏈」「具名引數用未知的名稱」「`bindTo` 傳變數」「同一個呼叫點中途換類別」「回傳陣列屬性」「unset 後讀屬性」等測試之後，剩下的存活項是觀察不到的（例如 mutation 不改變行為、`currentCalledScope` 進入時就相同）或編譯器產生不出來的形狀（捕捉的變數不會是未定義、方法的函式只會是方法、`$this->n += $x` 不是葉）。

**runner 上的前後對照（`a2316b1` 對 main `2380052`，run 47666643141 的 amd64 為 Xeon 6975P，47666653026 為 EPYC 7763）：**

| 情況 | Xeon 6975P | EPYC 7763 | arm64（兩次） |
|---|---|---|---|
| method | −65.6% | −69.0% | −67.4%／−64.6% |
| closure | −75.4% | −76.3% | −77.9%／−76.7% |
| 審查者的九種形狀 | −6.1%～+1.8% | −7.4%～−0.7% | −1.5%～+2.1% |
| VMLeafCalls（第四批） | −1.7%～沒有差異 | −3.5%～+3.2% | 沒有差異～+0.4% |
| recursion | −1.0% | 沒有差異 | +1.3%／−1.0% |
| fib（VMDispatch） | +0.5%～+1.8% | −0.9%～沒有差異 | +0.9%～+1.2%／−1.7%～−2.0% |
| array_assoc | +3.9% | +2.0% | +1.0%／+0.2% |
| generator | −2.5% | −5.3% | 沒有差異／+2.7% |
| 其他工作量 | −1.8%～沒有差異 | −2.8%～+2.1% | −0.8%～+1.4% |

- recursion 與 fib 在 arm64 的兩次量測方向相反，不是這批的成本。VMLeafCalls/taken 在 EPYC 7763 +3.2%、在 Xeon 6975P −1.7%，兩種 amd64 方向相反，arm64 +0.2%／+0.4%。
- array_assoc 在兩種 amd64 上都慢 2%～4%。它的配置次數沒變，所以關閉開關的計數從來沒有執行；路徑上唯一多出的是 opFast 入口的一個 nil 判斷。M3 上 main 與 head 交錯各 8 次，369.6 對 369.7 µs，沒有差異。判斷為位置效應。
- 每次執行的記憶體：有環被關掉的情況多 1～1.3 KB（副本與計數），其他工作量不變。

**和 PHP 的比值（`a2316b1`，run 47666643141，Phego／`php -n`，amd64 為 Xeon 6975P）：**

| 工作量 | amd64 | arm64 | 第五批（`d379c84`）amd64／arm64 |
|---|---:|---:|---|
| arith | 2.9 | 2.6 | 3.3／2.6 |
| float | 2.9 | 3.0 | 4.1／3.1 |
| concat | 6.9 | 8.5 | 7.1／7.5 |
| array_rw | 7.9 | 6.7 | 9.0／8.3 |
| array_assoc | 7.5 | 6.3 | 8.5／6.7 |
| array_foreach | 8.7 | 8.7 | 10.5／9.4 |
| call | 4.0 | 3.4 | 4.1／3.7 |
| recursion | 2.9 | 1.9 | 3.0／2.3 |
| method | 4.6 | 4.2 | 13.7／13.4 |
| closure | 3.0 | 2.8 | 12.5／13.9 |
| generator | 8.2 | 7.8 | 8.3／9.2 |

這次 PHP 的時間和第五批那次不同（例如 arith、float 的 PHP 欄），所以 method 與 closure 以外的比值變化主要來自 PHP 那一側，以 stage9-pair 的前後對照為準。還是 0/11 達標。空程式一次執行是 4,172 ns（amd64）與 3,246 ns（arm64），PHP 是 10 ns。

**沒有採用與還沒做的。**

- 審查者建議的擴大範圍：零參數的 getter（`$a->get()`）、以 PushTemp 傳引數的呼叫（`$s = ($s + $a->add($i)) % N`）還不是葉呼叫；執行期才知道的被呼叫者步數目前以名稱加參數個數查表，同名同參數個數但長度不同的葉函式只有第一個走快速路徑。改成由 fCall 在執行時自己檢查步數，可以拿掉兩張查表。
- `#[\NoDiscard]` 與 `#[\Deprecated]` 目前在 `Compile` 回報不支援。支援它們時，葉函式分析要排除帶這兩個屬性的函式，否則 Drop 併入呼叫會吞掉警告。
- 現在最慢的是 array_foreach、concat、generator、array_rw（6.3～8.7 倍），都和呼叫無關，下一步是陣列與字串的表示法。

## 獨立審查後的修正

三位獨立審查者檢查了 bb8e49a，共跑 416 個端對端探測。確認的問題都以 PHP 8.5.12 固定映像的實際輸出為準修正，每項有回歸測試（`w17_hardening_test.go`、`internal/runtime/w17_hardening_test.go`、`w17_review_probes_test.go`、`internal/vm/review_test.go`）。

**PHP 原始碼不能讓宿主程序崩潰。** 長運算式的 lowering、陣列的釋放與比較改成不靠 Go 堆疊遞迴。超過上限時回報 PHP 自己的錯誤：

| 情況 | Phego 的上限 | PHP 8.5.12 在 linux/arm64 映像的實測 |
|---|---|---|
| 運算式巢狀（含 `1+1+…` 這類鏈），`ir.MaxExpressionNesting` | 100,000，超過回編譯錯誤 `Maximum call stack size of 8339456 bytes … reached during compilation. Try splitting expression` | `+` 鏈 55,000 項可編譯，60,000 項起同一個 fatal。`$a[0]…` 鏈 30,000 可以，50,000 fatal |
| 陣列比較的巢狀，`runtime.MaxComparisonNesting` | 100,000，超過丟出 `Error: Maximum call stack size reached during comparison` | `==` 30,000 層可以，40,000 層起丟出。`===` 60,000 可以，70,000 起丟出 |
| 回傳值匯出 | 256 層、1,048,576 個元素，超過回 `ResourceError` | 不適用（宿主介面） |

Phego 的上限都高於 PHP 的門檻，所以 PHP 能編譯或比較的程式 Phego 也能。PHP 的門檻取決於平台的堆疊大小，介於兩者之間的程式 PHP 會失敗而 Phego 會成功。PHP 自己在 300,000 層的 `unset` 會 segfault，Phego 能正常釋放。

**限制的實際行為和文件一致。**

- `Limits.Memory` 大於 0 時 `Run` 回報 `UnsupportedError`，直到記憶體計量完成。
- `Limits.Diagnostics` 只限制紀錄的筆數，超過後不再記錄，執行繼續，顯示不受影響。
- `Limits.Frames` 為 0 表示不設上限，專案負責人於 2026-11-12 決定照 PHP。
- `Engine.Close` 取消進行中的編譯與執行。`Compile` 在解析與 lowering 中檢查 context。
- 內部錯誤是 `*InternalError`（PHG9000）。清理期限從拆除開始計時，不是從執行開始。

**PHP 可見行為的修正。** 字串插值兩段時延後讀取、三段以上逐段轉字串。元素寫入的順序是容器檢查、讀鍵、轉換鍵、讀值、寫入。單獨一個變數當陳述式不發警告。`??=` 右邊的單純變數用目標那一行。宣告和內建函式同名的函式回報 PHP 的 `Cannot redeclare function`。

**Codex 審查後的修正。** 名稱比對只折疊 ASCII 字母（`internal/phpname`），`É()` 與 `é()` 是兩個函式，前端、HIR、編譯器與 VM 共用同一個規則。只用 `\r` 換行的檔案行數和語法分析器一致。`unset($u[$k])` 先警告容器再讀鍵。排隊等名額的執行遇到 `Close` 以取消結束。大字串串接每 4 MiB、大型共用陣列的複製每 65,536 個元素檢查一次取消。`RunFile` 在開檔前拒絕無法強制的記憶體上限。

**被淘汰的比較候選已移出正式程式碼。** closure 與合併指令只留在測試檔。frame、區域變數與取消檢查的其他候選需要改動直譯器內部，已刪除，上表的量測結果保留為證據。

## 已知缺口

- **無窮遞迴在預設設定下沒有東西會擋**：PHP 靠 memory_limit（`php -n` 為 128 MB）以 `Allowed memory size exhausted` 結束。Phego 還沒有記憶體計量，實測每層約 1.1～1.5 KB（100,000 層 183 MB，1,000,000 層 1.52 GB），會一路成長到宿主記憶體用完。只有 `Limits.Steps`、`Limits.Frames`、context 或 `Close` 能停止。
- **`Limits.Memory` 尚未計量**：Runtime 還沒有邏輯記憶體的帳，設定它會被拒絕。
- **編譯沒有提早結束的工作量上限**：100 萬個陳述式要約 1.7 秒、1.6 GB 才回報程式太大。可以用 context 取消。
- **編譯器本身仍是遞迴**：`internal/vm` 的運算式編譯受 100,000 層上限保護，約 43 MB 堆疊，尚未改成迭代。
- **`exit(` 跨行時引數 Deprecated 的行號**：PHP 用右括號那一行，HIR 沒有這個資訊。
- **呼叫宿主註冊的函式**：`Config.HostFunctions` 的函式還不能從 PHP 呼叫，`Compile` 回報不支援。
- **在字串中間改寫位移仍複製整個字串**：改寫迴圈是平方時間。要原地改寫得知道字串只有一個持有者，目前字串是 Go string，沒有持有者計數。延長字串的寫入已是線性。
- **字串位移超過 PHP 的記憶體上限**：PHP 以 `Allowed memory size exhausted` 的 fatal 結束，而且會先印出同一行之後的輸出；Phego 在 128 MiB 回報 `ResourceError`。
- **參數預設值的 intern 判斷是保守的**：可能拒絕少數 PHP 能正常執行的預設值。
- **編譯期警告以 E_WARNING 過濾**：PHP 用的是 E_COMPILE_WARNING，error_reporting 只關其中一個位元時結果會不同。
- **編譯期 fatal 之前的編譯期警告會遺失**：`Compile` 只回傳 `PHPError`。
- **兩個元素之間參照指定的運算式值**：`$x = ($a[0] = &$b[0])` 在 `Compile` 回報不支援。單獨成為陳述式的 `$a[0] = &$b[0];` 可以執行。
- **從元素解構參照的運算式值**：`$y = ([&$a] = $x[0])` 在 `Compile` 回報不支援；`$y = ([&$a] = $x)` 與單獨成為陳述式的寫法可以執行。
- **`[&$a] = f()`**：PHP 會發出 `Attempting to set reference to non referenceable value` 的 notice 再照值讀取；Phego 沿用第三階段「參照到函式呼叫結果」的不支援回報。執行期 FetchDim 的容器暫存器不是參照時也以 Unsupported 結束，編譯器不會產生這種 bytecode。
- **沒有參數表的函式不受參照檢查**：格式 1.6 的驗證器只在被呼叫函式記錄了參數表時，拒絕以 Call 把參照送給傳值參數。編譯器產生的函式都有參數表，手寫的 bytecode 可以省略，舊版檔案則都沒有。被呼叫端的 Store 會解開參照，不會造成記憶體問題。
- **`$GLOBALS` 與 `global $$name`**：`Compile` 回報不支援。全域變數目前只能以編譯時已知的名稱取得。
- **`func_get_args()`、`func_num_args()`**：內建函式，屬於模組工作包。
- **把不是變數的值以名稱或不定參數傳給傳參照參數**：`f(r: 1 + 2)` 與 `f(r: g())` 沿用第三階段的不支援回報。PHP 對字面值是執行期的 `Error: f(): Argument #1 ($r) could not be passed by reference`，對函式回傳值是 `Only variables should be passed by reference` 的 notice。
- **heredoc 當第一個引數時的引數列行號**：PHP 不認得被呼叫函式時，後面單純變數引數的警告報在 heredoc 內容的那一行，Phego 報在 heredoc 開頭那一行。HIR 的字面值只記開頭的行。
- **引數列行號由下一個 token 決定的情況**：PHP 不認得被呼叫函式，而且第一個引數是 magic constant，或是名稱為 `array`、`list`、`fn`、`function`、`match` 的具名引數時，若後面的逗號或冒號換到下一行，PHP 的行號是下一行，Phego 是 token 自己那一行。原因推測是 PHP 的 parser 要多讀一個 token 才建立這些節點，還沒有讀原始碼確認。
- **函式宣告和呼叫寫在同一行、而且呼叫在前**：HIR 沒有欄位資訊，同一行的宣告一律視為在呼叫之前。`f(\n$u); function f() {}` 的前半段若和宣告擠在同一行，警告的行號會和 PHP 不同。
- **`error_reporting` 的 INI 值只接受十進位整數**：PHP 的 `-d` 也接受 `E_ALL` 這類運算式。
- **依 CPU 架構而異的預先定義常數**：CHAR_MAX（arm64 為 255，amd64 與 386 為 127）與 PHP_BUILD_DATE 在 `Compile` 回報不支援；profile 要有架構欄位才能給值。
- **STDIN、STDOUT、STDERR**：值是資源，`Compile` 回報不支援，等資源與串流的工作包。
- **預先定義常數上的運算只在常數運算式與 match 條件裡折疊**：PHP 把一般運算式裡的 `PHP_INT_MAX + 1` 也折成常數，Phego 在執行時算，結果相同，目前沒有觀察到可見的差別。
- **含預先定義常數的參數預設值的警告行號**：`function f($a = "5x"\n + PHP_INT_SIZE)` 的 `A non-numeric value` 警告 PHP 報在 PHP_INT_SIZE 那一行，Phego 報在參數的行；折疊時移動 CG(zend_lineno) 的機制還沒查清楚。
- **以執行期才算出的值為值的使用者常數當參數預設值**：PHP 對不計數的結果才快取預設值；Phego 把常數名稱的預設值一律當成可快取的純量。目前能寫出的常數值都在編譯期折成字面值，看不出差別。
- **`#[\Deprecated]` 等常數屬性**在 `Compile` 回報不支援。
- **match 沒有 jump table**：PHP 對至少兩個整數或字串字面值的條件用 hash 查表，Phego 依序比較，條件很多時較慢，結果相同。
- **`define()`、`constant()`、`defined()`**：內建函式，屬於模組工作包；`const` 以外沒有辦法在執行期宣告常數。
- **執行期 fatal 的公開介面**：宣告類別失敗的 fatal 以 `PHPError` 的 `CompileError` 種類回報，`Diagnostic` 沒有欄位放 fatal 後面的 stack trace，所以 log 管道的那一筆只有訊息與位置。display 管道的文字是完整的。加一個 `FatalError` 種類與 `Diagnostic.Trace` 欄位是只增加的公開介面變更，等專案負責人決定。對照測試在 log 模式自己補上 `#0 {main}`，fixture 只在頂層觸發這種 fatal。
- **類別描述每次執行重建**：`Program` 只共用類別表，W-13 的類別物件每次請求從頭建立。宣告很多類別的程式每次請求都付這個成本，等編譯快取的工作包（W-23）把描述拆成唯讀與當次兩層。
- **以名稱把元素或屬性傳給執行期才知道的被呼叫者的傳參照參數**：`$o->m(r: $a[0])` 與含 nullsafe 的 `$o->m($p?->q)` 遇到傳參照的參數以 Unsupported 結束，不會把複本交給函式。位置引數（`$o->m($a[0])`、`$f($p->q)`）在七 B 起照 PHP 處理。
- **把 `$a[]` 傳給執行期才知道的被呼叫者**：`$f($a[])`、`$o->m($a[])` 在 `Compile` 回報不支援。PHP 在參數傳參照時新增元素，否則拋出 `Cannot use [] for reading`，目前沒有指令能在執行期拋出這個錯誤。
- **兩個不同型別的 typed 屬性綁在同一個參照**：`$a->i = &$a->s`（一個 int、一個 string）PHP 以 `Reference with value of type ... is not compatible with property ...` 拒絕。Phego 只檢查值能不能指定給目標屬性，之後寫入才報出不同的錯誤。透過參照 `++` 一個 typed int 屬性超出範圍時，訊息也和 PHP 不同。
- **`??=` 的目標是屬性底下的元素、而且運算元有副作用**：`$o->p[f()] ??= 1` 在 `Compile` 回報不支援。PHP 把目標編譯兩次但共用運算元的結果，這裡只在運算元是變數與字面值時才這樣做。
- **closure 當屬性預設值**：`public $p = static function () {};` 與 static 屬性的同樣寫法在 `Compile` 回報不支援。屬性預設值目前以快照保存，放不了物件。類別常數、全域 `const` 與參數預設值裡的 closure 可以執行。
- **循環回收不會在候選數量到門檻時自動啟動**：PHP 在可能的循環根累積到 10,001 個時回收一次，Phego 只在請求結束時回收。大量 `$this` 與 closure 互相持有的物件，解構子因此都排到 `end` 之後。這在 main 的一般物件循環就是如此，沒有內建函式能手動觸發。
- **callable 裡的 `parent::m` 形式**：`['B', 'parent::m']`、`[$this, 'self::m']` 這類陣列，PHP 發出 `Callables of the form ["B", "parent::m"] are deprecated` 後呼叫那個方法，Phego 當成方法名稱而找不到。動態呼叫裡的 `'self::m'`、`'parent::m'`、`'static::m'` 字串也還不認得，只有 `Closure::fromCallable` 認得。名稱裡含 `::` 而前半不是類別的字串（例如 closure 的名稱），PHP 報未定義的函式，Phego 報找不到類別。
- **`Closure` 方法的 backtrace 與具名引數**：經由 `call` 進入的 frame 在 backtrace 裡把具名引數印成位置引數；對 `__call` 做成的 closure 呼叫 `call` 時少了中間 `A->zz(...)` 那一格；以陣列 `[$f, '__invoke']` 動態呼叫時少了 `Closure->__invoke(...)` 那一格。`$f->call(x: 1)` 少了 `newThis` 時，PHP 報引數個數不足，Phego 報 `Argument #1 ($newThis) not passed`。對 `__call` 做成的 closure 以 `newThis:` 具名呼叫 `call` 會被當成少了引數。
- **`Closure::getCurrent()` 在 `call` 裡**：PHP 回傳的是另一個物件，Phego 回傳原本的 closure。
- **在物件方法裡以 `['A', 'zz']` 呼叫不存在的方法**：類別同時有 `__call` 與 `__callStatic` 時，PHP 報 `Non-static method A::zz() cannot be called statically`，Phego 呼叫 `__callStatic`。
- **帶前導反斜線的函式名稱字串**：`$f = '\\Foo\\strlen'; $f()` 的錯誤訊息，PHP 保留反斜線，Phego 去掉。main 上就是如此。
- **`Closure::call` 釋放引數的順序**：PHP 先釋放新的 `$this` 再釋放引數，Phego 相反。只有兩者都只剩這一個持有者、而且都有解構子時看得出來。未捕捉錯誤時的順序已照 PHP。兩次審查都指出這一項。
- **對 `Closure` 方法做成的 closure 呼叫 `call`**：`$b = $f->bindTo(...); $b->call($o)` 這類寫法以 Unsupported 結束。對一般 closure 與 `__call` 做成的 closure 呼叫 `call` 可以執行。
- **執行期才知道名稱的內建函式到執行期才拒絕**：`$f = 'strlen'; $f('abc')` 與 `Closure::fromCallable($name)` 在執行到時以 Unsupported 結束，之前的輸出已經寫出。名稱是執行期的值，`Compile` 看不到；寫成字面字串的在 `Compile` 拒絕。`callable` 型別接受內建函式的名稱。
- **箭頭函式結束的行**：PHP 把行號計數器停在箭頭函式運算式結束的那一行，也就是 parser 多讀的下一個 token 所在的行。Phego 取運算式裡最大的行號，下一個 token 換行時會差一行，只影響同一個陳述式裡後面才發出的警告。
- **逐暫存器活性分析的工作量上限**：超大函式超過上限後不再分析，只被暫存器持有的 closure 要等暫存器被覆寫才釋放。審查在大小限制內做不出會碰到上限的程式（3,000 個陳述式仍準時釋放，更大的被「program too large」拒絕），所以沒有觀察到差別，也還不能排除。
- **closure 的捕捉另外配置**：有 `use` 的 closure 建立時多一次配置放捕捉的值。把少量捕捉放進物件同一塊記憶體是審查提出、還沒做的改進。
- **回傳參照的函式與方法**：generator 以外，在 `Compile` 回報不支援。`fn &() => ...` 可以宣告與呼叫，但 `$r = &$f()` 仍屬「參照到函式呼叫結果」，在 `Compile` 回報不支援，所以還拿不到它回傳的參照。它回傳的是函式呼叫的結果時，一律發出 `Only variable references should be returned by reference`，PHP 只在那個結果不是參照時才發。
- **stdClass、Closure、Stringable 與 Core／SPL 例外類別以外的內建類別與介面**：`new ArrayObject`、`extends JsonException`、`implements Countable`、`implements ArrayAccess` 等在 `Compile` 回報不支援，不會被當成不存在的類別。名稱清單由固定映像的 `get_declared_classes()` 等產生（`internal/vm/classes_gen.go`）。
- **其他擴充的例外類別與 `FiberError`**：`JsonException`、`DateException`、`Random\RandomException` 等在 `Compile` 回報不支援，等各自的模組。
- **執行期才知道名稱的內建類別到執行期才拒絕**：`$c = 'ReflectionClass'; new $c` 這類寫法在執行到時以 PHP 的 `Class "ReflectionClass" not found` 結束，之前的輸出已經寫出，而且看起來像 PHP 的錯誤。名稱是執行期的值，`Compile` 看不到。
- **`Closure::call` 與 `__invoke` 的引數存活時間**：PHP 的內部 frame 自己持有一份引數，暫時的物件引數在 closure 的變數之後才釋放。Phego 在釋放參數變數時就釋放它。
- **迴圈後的小段落多一個跳躍**：有 `break N`、`continue N` 或 `return` 要釋放迭代器的迴圈，正常結束時多執行一個跳過小段落的 Jump。把小段落放在迴圈回邊的 Jump 後面可以省掉，跳出點和迴圈之間沒有 try 時也可以照舊把 Drop 寫在原地。
- **方法與函式呼叫跨行時引擎錯誤的行號**：`$o\n->\nnom()` 與 `nofn\n(` 的 `Call to undefined ...`，PHP 報在名稱那一行，Phego 差一行。`new` 與 `throw` 已照 PHP。
- **例外物件的屬性被 `unset` 之後**：子類別 `unset($this->message)` 再呼叫 `getMessage()`，PHP 發出 `Undefined property` 警告；`unset($this->file)` 之後則是 `must not be accessed before initialization` 的 Error。Phego 安靜地讀到 null。
- **重新宣告內建類別的時機**：`echo "a"; class LengthException {}` PHP 先印出 `a` 才在執行期報 `Cannot redeclare`，Phego 在 `Compile` 就拒絕。
- **例外表的索引和整個函式一樣長**：有 `try` 的函式，驗證器與 VM 各配置幾個和指令數一樣長的陣列。三個各約四萬行、都含 `try` 的函式會先碰到驗證的工作量上限，訊息是 `a program beyond the bytecode limits`。索引只涵蓋有 handler 的那一段可以省下這些。
- **超過驗證上限時的說明文字**：資料流檢查碰到上限時，訊息後面接的是 `invalid register or control flow`，其實不是控制流程有錯。
- **finally 的進出比一般指令重**：Leave 與 EndFinally 各掃描一次 frame 的暫存器來釋放不再使用的值，沒有例外時 `try`／`finally` 的迴圈因此比同樣工作量的迴圈慢 22%，有例外表的函式每次返回也多一次掃描（約 6%）。編譯時就知道沒有東西要釋放的情況可以跳過掃描。
- **沒有活性資訊的函式在處理區塊入口不釋放暫存器**：超過逐暫存器分析工作量上限的函式，try 區塊裡還沒用完的暫存值要等暫存器被覆寫或函式返回才釋放，解構子因此延後。例外物件與回傳值本身不受影響。
- **常數陣列當 `throw` 的運算元時的行號**：`throw [\n1,\n2];` 的 `Can only throw objects`，PHP 報在最後一個元素那一行，Phego 報在陣列開頭那一行。
- **已離開的 frame 的引數**：函式結束時才解構的物件，backtrace 裡 `Closure->call(...)` 等內部方法那一格的陣列與物件引數顯示成 NULL，`__call` 的 closure 那一格沒有引數。純量引數照 PHP 顯示。
- **對物件做陣列寫入**：`$o = new stdClass; $o[] = 1;` PHP 是可以捕捉的 `Cannot use object of type stdClass as array`，Phego 在執行到時以 Unsupported 結束。main 上就是如此。
- **巢狀呼叫的深度上限是 12,000 層**：解構子、magic method、`__toString` 互相巢狀超過這個深度時拋出 PHP 的 `Maximum call stack size ... reached`。PHP 的門檻取決於 C 堆疊大小，兩邊觸發的深度不同。巢狀恢復 generator 也算在這 12,000 層裡，而且從階段八 B 起它們不再用掉 Go 堆疊，這個數字只是模型。PHP 8.5.12 在 arm64 映像上，foreach 一層層恢復的 generator 鏈到 20,803 層才丟出這個錯誤，`$g->current()` 的鏈到 26,004 層，Phego 在 12,000 層就丟出。照每種恢復實際用掉的 C 堆疊分開計算，才能和 PHP 一致，其他平台的門檻還沒量。
- **丟棄很長的委派鏈仍用 Go 堆疊**：丟棄 generator 是從 Go 發出的恢復（`destroyGenerator`），一層一層丟棄 20,000 層的 `yield from` 鏈（`break` 跳出，或請求結束）需要超過 32 MB、不到 128 MB 的 Go 堆疊。Go 的堆疊會長到 1 GB，所以不會失敗，只是用量和層數成正比。main 上就是如此。
- **exit 被解構子的例外取代後的結束碼**：`exit(5)` 展開時，解構子丟出的例外取代了 exit，例外被接住後腳本正常結束，PHP CLI 的結束碼仍是 5，Phego 是 0。main 上就是如此。
- **委派對象中止後的 ClosedGeneratorException 少了 generator 那幾格**：外層正 `yield from $in` 時，直接對 `$in->throw()` 丟進沒人接的例外讓它中止，之後呼叫外層的 `valid()`。PHP 的例外位置是外層 generator 的 `yield from` 那一行，trace 有 `outer(Object(Generator))` 與 `Generator->valid()` 兩格。Phego 報在呼叫 `valid()` 的那一行，trace 只有 `{main}`。這個例外由 `genCurrentAfter` 以巢狀恢復丟進外層，錯誤經 `genErr` 傳回，推測因此沒有 generator 的 frame，還沒有確認。main 上就是如此。
- **腳本結束時 generator 產生的物件解構順序**：foreach 一個以物件為 key 和值的 generator，之後再用方法走訪另一個，腳本結束時 PHP 的解構順序是 `Dv2, D2, D2, Dv2`，Phego 是 `Dv2, D2, Dv2, D2`，原因沒有查。main 上就是如此。
- **很深的 `yield from` 鏈每次恢復的成本和深度成正比**：每次恢復都沿著委派鏈找最內層的 generator（`genCurrentAfter`），並把每個委派者的 frame 放上堆疊（`genPush`）。PHP 快取最內層，成本接近固定。審查者在本機負載下量到 20,000 層的鏈 PHP 約 1 秒、Phego 十幾秒，這不是 CI 的數字。main 上就是如此。
- **沒有活性資訊時的 generator**：超過活性分析工作量上限的函式裡，暫存器保留的值會讓 force close 時 `yield` 的錯誤、`finally` 的順序與解構子的時機和 PHP 不同（例如 `Cannot yield from finally in a force-closed generator` 變成未捕捉）。和 main 相同。
- **回報未捕捉錯誤之後才解構的物件，它的解構子再出錯**：`f(new D)` 在 `f` 裡出錯，D 的解構子又拋出錯誤或 `exit` 時，PHP 印出第二個 fatal 或採用 `exit` 的結束碼。Phego 執行解構子，丟掉它的錯誤。未捕捉錯誤之後，關機解構子裡的 `exit("字串")` 把結束碼設成 0，PHP 維持 255。
- **trait 組合的少數錯誤訊息**：抽象方法由父類別或另一個 trait 滿足時的檢查順序、巢狀 trait 的抽象方法簽章文字、兩個 trait 屬性衝突時先列哪個名稱、`insteadof` 與別名規則的檢查順序，和 PHP 不同。這些都是 fatal，只差訊息。
- **常數運算式裡的 `parent::X`、`self::X`**：存取不到時 PHP 的訊息照寫法印 `parent::X`，Phego 印解析後的類別名稱。
- **類別常數不在第一次 `new` 時求值**：`class A { const Z = UNDEF; } new A;` PHP 在 `new` 時報錯，Phego 到讀取常數時才報。
- **綁定參照到 readonly 或 magic 屬性的檢查順序**：`$o->r = &$x` 對 readonly 屬性會先轉換 `$x` 的值才報錯。對只有 `__get`／`__set` 的屬性，PHP 拋出 `Cannot assign by reference to overloaded object`，Phego 以 Unsupported 結束。
- **`$u->p = &$x` 而 `$u` 未定義**時多一個 `Undefined variable` 警告。
- **private 或 protected 的解構子**：PHP 在範圍外釋放物件時拋出 `Call to private D::__destruct() from global scope`，請求結束時則發出警告後略過。Phego 照樣執行它。
- **自我參照的類別常數**：`const X = self::Y; const Y = self::X;` PHP 的訊息是 `Cannot declare self-referencing constant self::Y`，backtrace 只有一格。Phego 寫成 `A::X`，多一格。
- **`(object)` 轉型的陣列帶有 mangled 的 key**（`"\0A\0p"`）：從類別外走訪時 PHP 看得到三個屬性，Phego 把它們當成 private／protected 而略過。
- **`function &__get`** 與其他回傳參照的 magic method 在 `Compile` 回報不支援（同回傳參照的函式）。
- **動態屬性沒有快速路徑**：inline cache 只處理宣告的屬性，stdClass 與其他動態屬性每次都走 W-13 的完整操作，約慢一倍。`new` 每個物件有三次配置，預設值每次從快照匯入。typed 屬性的快速路徑只認六種單純型別，`?int`、union 與類別型別都走完整的轉換。這三項都是審查提出、還沒做的改進。
- **型別字串只驗證形狀**：手寫 bytecode 可以宣告 static 的 `__construct` 或參數個數不對的 magic method，PHP 的編譯器會拒絕。執行期不會因此出現記憶體安全問題，行為則沒有定義成和 PHP 相同。
- **暫存器釋放會登記 GC 的可能根**：讀取變數裡的物件到暫存器再釋放，會把它登記成循環回收的候選，PHP 讀取變數不動參照計數。大量不同的物件各被讀過一次時，自動回收可能比 PHP 早觸發，只有循環垃圾的解構時機看得出來。
- **走訪物件時 key 一律是字串**：PHP 對整數樣子的屬性名稱給整數 key。
- **簽章相容的判斷是保守的近似**：參數與回傳型別以 union 的成員逐一比對，交集型別（`A&B`）與 `callable`、`iterable` 的特殊規則沒有完整實作，可能拒絕或接受少數 PHP 判斷不同的宣告。
- **`declare(ticks=1)` 與 `declare(encoding=...)`** 編譯成沒有作用。tick 函式要靠內建函式註冊，目前觀察不到差別。
- **generator 比 PHP 慢 10 到 20 倍**：在 CI 的 runner 上，foreach 走訪 generator 每個元素 Phego 約 260 ns（amd64）與 491 ns（arm64），PHP 8.5.12 約 24 ns 與 37 ns，send 迴圈差到約 20 倍。恢復本身只占約 13%，大部分是每條指令的一般成本，走訪陣列也慢 PHP 約 32 倍，要在整個 VM 處理（見階段八 B 的效能一節）。
- **send 迴圈的時間隨程式碼位置起伏**：同一份程式在不同 CPU、不同 commit 之間和 main 相差 −3% 到 +14%，連沒有改動的 VMDispatch 也會差 5% 以上。本機模擬時 send 比 main 多做約 1% 的工作，CI 量不出這麼小的差別。
- **其他內部介面的 tentative return type**：只有 Iterator 與 IteratorAggregate 有這個判斷。`Countable`、`ArrayAccess` 等介面在 `Compile` 仍回報不支援，等它們的工作包時一起做。
