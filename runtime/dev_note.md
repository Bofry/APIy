# 開發記要


### 1. 概要/原則

#### 1.1 通用:
   1. 型別函式若實作更新數值操作的函式，原則上以 **指標接收(pointer receiver)**，其餘使用 **值接收(value receiver)**。
      ```go
      // value receiver
      func (t Type) GetXxx() any {...}
      // pointer receiver
      func (t *Type) SetXxx(v any) {...}
      ```
   2. 須提供 InitXxx 的方法，並回傳 值 本身，如下所示：
      ```go
      // ✅ 符合，回傳 值本身
      func InitDuration(...) Duration
      // ❌ 不符合，不以 指標 回傳
      func InitDuration(...) *Duration
      ```
   3.

#### 1.2 Decimal 型別:
   1. 小數位數精度 `38`
      ```go
      const _DecimalFracPrecision = 38
      ```
      > 📝 **主流資料庫 decimal 規格比較：**
      >  | database name | M(precision) | D(scale)     | remark
      >  |---------------|--------------|--------------|--------
      >  | MySQL/MariaDB | 1~65         |     0 ~ 30   | D <= M
      >  | PostgreSQL    | 1~1000       | -1000 ~ 1000 |
      >  | SQL Server    | 1~38         |     0 ~ 38   | D <= M
      >  | Oracle        | 1~38         |   -84 ~ 127  |
      >  | IBM Db2       | 1~31         |     0 ~ 31   | D <= M
      >
      > 💡 專案 big.Rat.FloatString() 呈現 decimal 數值，故以 D(scale) 欄作為參照依據，定義小數位數精度。
   2. 針對 \*big.Int/\*big.Float/\*big.Rat 等 非有限值 情況的轉換：
      |         | *big.Int | *big.Float | *big.Rat |
      |---------|----------|------------|----------|
      | NaN     |   nil    |    nil     |    nil   |
      | ±Inf    |   --     |    inf     |    --    |
      > 📝 Decimal 為 NaN 時若轉換為 big.Int/big.Float/big.Rat 時以 nil 表示，反之亦然。
      >
      > 📝 Decimal 為 ±Inf 時，可與 big.Float，互相轉換，另外其他型別則抛出 error。

#### 1.3 Number 型別:
   1. 內部以 `uint64` 儲存數值、 `NumberType` 表示數值為 `int`/`uint`/`float`，配合 flag 表示非有限數值 (NaN/±Inf)。
   2. NumberType 並非固定不變，會依據 SetXxx(...) 操作改變 NumberType。
      ```go
      n := InitInt64Number(255) // 此時 n 的 NumberType 為 Int
      n.SetFloat64(3.14)        // 此時 n 的 NumberType 變更為 Float
      fmt.Println(n.Kind())     // 輸出: Float
      ```
      > 📝 這個設計符合大多數操作行為，關鍵在於可以避免精度損失或發生無法解釋的情況，如：
      > ```go
      > n := InitFloat64Number(0.1)
      > n.SetInt64(math.MaxInt64)  // ⚠️ 假設不改變 n 的 NumberType 情況，此操作
      >                            // 後 NumberType 仍為 Float，儲存值會因為精度
      >                            // 問題表示為 9223372036854775808，無法精確表
      >                            // 示 9223372036854775807(math.MaxInt64)。
      > var to int64
      > err := n.ToInt64(&to) //💥 轉換 int64 時，出現 out of range 錯誤
      > ```
   3. 針對 SetString() / UnmarshalText() / UnmarshalJSON() 時，會依據下面
      情況變更 NumberType：
      1. 當輸入字串為 `NaN`/`±Inf` 時: NumberType 為 `float` 保存 NaN/±Inf
      2. 當輸入字串為 `0x...`/`0b...`/`0o...` 時: NumberType 作為無號的 `raw`。
         > ⚠️ 拒絕任何 '+'、＇—＇ 符號。
         >
         > MarshalJSON() 時會使用 json string 表示為 `0x...`。
      3. 當輸入字串為 `0x.p..`、e科學表示 或 包含小數點 時: NumberType 為 `float`、`int`；若小數部份為 0 且數值範圍在 float64 尾數上下限範圍(2<sup>53</sup><sub>-1</sub>~-2<sup>53</sup><sub>-1</sub>)內時，則 NumberType 為 `int`。
      4. 當輸入字串為 `0...` 時: 值會以 10 進制解析，NumberType 為 `int`、`uint`或`float` 視值落在哪個型別的上下限數值範圍決定。
   4. 針對 \*big.Int/\*big.Float/\*big.Rat 等 非有限值 情況的轉換：
      |         | *big.Int | *big.Float | *big.Rat |
      |---------|----------|------------|----------|
      | NaN     |   nil    |    nil     |    nil   |
      | ±Inf    |   --     |    inf     |    --    |
      > 📝 Number 為 NaN 時若轉換為 big.Int/big.Float/big.Rat 時以 nil 表示，反之亦然。
      >
      > 📝 Number 為 ±Inf 時，可與 big.Float，互相轉換，另外其他型別則抛出 error。

   > 📌於另外的 encoding 套件中，尚需加入額外的 MarshalJSON(...Opts) 的方法，作為提供非
   > 有限值(non-finite)以及 NumberType 為 `raw` 時的序列化輸出，。
   > (註: 提供 safe_mode (名稱暫定) 作為與其它系統的通用格式。 )

#### 1.4 Timestamp 型別:
   1. 為減少浮點數精度損失情形，部份操作會透過 big.Rat/big.Int 操作。
   2. Timestamp 轉換為 浮點數 時，小數位數精度並非固定，是依照 Timestamp 的精度決定。

#### 1.5 Duration 型別:
   1. 重寫自訂的 ParseDuration() 擴充 time.ParseDuration() 的解析範圍；原本僅能解析 `15h4m`，擴充至 `2w3d`，並允許單位與數值間空白字元。
   2. SetString() 接受十進制數字，基底單位預設為 nanosecond。
      > 📌 於另外的 encoding 套件中，尚需加入額外的 UnmarshalText(...Opts) 的方法，
      > 作為處理缺少單位時，可於配置檔為數值指定基底單位。另外提供 MarshalText(...Opts)
      > 方法，可指定輸出格式或基底單位。
   3.

$~$

### 2. 慣例

1. 每個主要型別分別各自獨立檔案，以利後續調整。
2. 每個 Value 實作介面函式在檔案中的配置順序為:
   - const(...) 定義
   - 全域 var(...) 定義
   - 初始化 init() 函式
   - type 定義
   - type 的 InitXxx(...) 函式
   - type 的非介面實作公開函式
   - Value 介面函式
   - gob.GobEncoder 介面函式
   - gob.GobDecoder 介面函式
   - encoding.BinaryMarshaler 介面函式
   - encoding.BinaryUnmarshaler 介面函式
   - encoding.TextMarshaler 介面函式
   - encoding.TextUnmarshaler 介面函式
   - json.Marshaler 介面函式
   - json.Unmarshaler 介面函式
   - IntegerConvertible 介面函式<br>
     函式依序為: ToInt, ToInt8, ToInt16, ToInt32, ToInt64, ToUint, ToUint8, ToUint16, ToUint32, ToUint64
   - FloatConvertible 介面函式<br>
     函式依序為: ToFloat32, ToFloat64
   - DecimalConvertible 介面函式<br>
     函式依序為: ToBigInt, ToBigFloat, ToBigRat
   - StringConvertible 介面函式
   - DurationConvertible 介面函式
   - TimeConvertible 介面函式
   - IntegerAssignable 介面函式<br>
     函式依序為: SetInt64, SetUint64
   - FloatAssignable 介面函式
   - DecimalAssignable 介面函式<br>
     函式依序為: SetBigInt, SetBigFloat, SetBigRat
   - StringAssignable 介面函式
   - DurationAssignable 介面函式
   - TimeAssignable 介面函式
   - type 的私有函式
3. 變數名 `z` 作為 `big.Rat` 值
    ```go
    z := new(big.Rat).SetFloat64(...)  // 回傳的 big.Rat 變數以 z 命名
    if z == nil {
      ...
    }
    ```
4. 防禦性斷言 assert()<br>
    使用 `if` 檢查並 `panic("assert(): ...")` 抛出錯誤訊息。
    ```go
    if z == nil {
      panic("assert(): ...")
    }
    ```
5. 包含 `_` 開頭的命名:
   1. `const`: 作為內部公開使用。
      ```go
      const _TimeLayouts = []string{...}
      ```
   2. 變數: 作為區塊範圍內局部/臨時作用，範圍不越過區塊。
      ```go
      for k, v := range data {
         var (
            key = reflect.ValueOf(k)
            val = reflect.New(rv.Type().Elem())
         )

         ptr, _val := extractPointer(val)
         err := toPtr(ptr, _val, v) // _val 是 val 去包覆後，
         if err != nil {            // 最底層的 reflect.Value
            return err
         }
         rv.SetMapIndex(key, val.Elem())
      }
      ```
      > 💡 用 `_` 開頭命名可以：
      > 1. 容易看出 `_val` 與 `val` 有本質上的關聯性，更像是 投影/分身 的意義。
      > 2. 避免再產生拼寫方式相異的命名，誤判兩個變數之間的關聯性。
      > 3. 程式語法中的單一 `_` 作忽略使用，可作為第1點兩者命名的區別，其中包含 `_` 開頭的命名可以適度忽略。(前面的例子在邏輯概念上 `_val` 同 `val`，但因為實際操作套件函式時，可能因為條件不允許/不合法，此時可以使用 `_` 開頭的命名避開)
      >
      > ⚠️ 缺點是在開發時要特別注意。
   3. 函式: 作為單一檔內函式，會忽略一些參數驗證。
      ```go
      func _toBoolPtr(p unsafe.Pointer, from Value) error {
         // 忽略檢查 p, from 是否為 nil 或是否合法
         return ConvertToBool(from, (*bool)(p))
      }
      ```
   4. 雙底線函式，如 `__Xxxx()`: 作為測試邏輯使用函式。
      ```go
      func __Ptr[T any](v T) *T {
         return &v
      }
      ```

$~$

### 3. 注意事項

1. big.Rat 注意事項
   1. SetFloat64()
      ```go
      z := new(big.Rat).SetFloat64(NaN)   // output: nil
      z := new(big.Rat).SetFloat64(±Inf)  // output: nil
      ```