---
title: ソリューション
---

## 小切手の答え

::: answer chk:mlib-what
1. Lean は、`match` の補助定義や再帰定義の方程式など、多くのコマンドに対して独自の宣言を作成します。誰も書いたものではありませんし、数えてみると図書館が実際よりも大きく見えてしまいます。
2. 定義は、それに関する事実があって初めて役に立ちます。それぞれの新しい概念には、加算、順序、各マップ、およびそれぞれの特殊なケースでどのように機能するかという、多くの小さな補題が付属しています。
3. 他の変更はプル リクエストの待機中にマージされ、それぞれが独自にビルドする 2 つの変更が一緒にライブラリを破壊する可能性があります。 Bors は現在の master ブランチの上にビルドされるため、master ブランチは常にビルドされます。
:::

::: answer chk:mlib-folders
1. 連続関数は `Topology`、導関数は `Analysis` (`Analysis/Calculus`)、素数は `Data/Nat/Prime` にあり、より深い理論は `NumberTheory` にあります。
2. Lean はコマンドを詳細化するときにエラー `Unknown constant` を報告するため、`#eval` は実行されません。二重逆引用符がその時点で名前をチェックします。 `nat.prime` という名前は mathlib3 のものです。 Mathlib 4 は `Nat.Prime` を書き込みます。
3. 行列式には、順列の合計とそれらに関する事実が必要です。 `Data/Matrix` は、多くのファイルを低コストでインポートできるように基本データを保持しますが、順列理論によりコストが高くなります。
:::

::: answer chk:mlib-imports
1. `Mathlib.Logic.Basic` は深さ 0 を維持し、`Mathlib.Order.Basic` は深さ 1 を維持します。 `Mathlib.Algebra.Group` は深さ 1 のファイルをインポートするため、その深さは 2 になり、`Mathlib.Algebra.Order` は深さ 1 と 2 のファイルをインポートするため、深さは 3 になります。
2. 少なくとも、それぞれの深さはもう一方の深さより 1 つ大きくなり、それ自体よりも大きくなります。この性質を持つ数値はありません。プログラムはエラー `import cycle through ...` で停止し、Lean は 2 回目のインポートを拒否します。
3. ファイル自体のみ。グラフ内でその上にファイルはないため、それに依存する他のファイルはありません。
:::

::: answer chk:mlib-namespaces
1. `F4.double`という意味です。名前空間の外では、`open F4` の後に `F4.double` または `double` と書きます。
2. `hf` のタイプのヘッドは `Function.Injective` なので、`Function.Injective.comp hf hg`。定理は、`f` と `g` が単射である場合、`f ∘ g` は単射であることを示しています。
3. `h` のタイプは `LT.lt a b` であるため、Lean は `lt_trans` のエイリアスである `LT.lt.trans` を検索します。作成者は、`h` が厳密な不等式であることだけを知っておく必要があります。
:::

::: answer chk:mlib-naming
1. `mul_comm`、および`add_nonneg`。 Mathlib にはこれらのステートメントが両方とも存在します。
2. `m < n.succ ↔ m ≤ n`: 左側は `lt`、`succ` の順で、`iff` が続きます。
3. `a / a = 1`。 Lean では `0 / 0 = 0` なので、`a ≠ 0` が必要です。 `#check div_self` の出力は、仮説 `(h : a ≠ 0)` を示します。
:::

::: answer chk:mlib-style
1. 警告があるとビルドが続行されるため、障害が積み重なってしまう可能性があります。エラーとして、障害により CI でのビルドが停止され、作成者が修復するか、宣言に `@[nolint ...]` とその理由をマークするまで、プル リクエストをマージできません。
2. `simp` は、最初に `mul_one` によって `x * 1` を `x` に書き換えるため、`simp` が左側を検索するときに左側が発生することはありません。ルールは `x` に記載する必要があります。
3. 削除すると、その名前を使用している各プロジェクトが一度に壊れてしまいます。エイリアスによって各プロジェクトに移動時間が与えられ、警告によって新しい名前が通知されます。
:::

## ソリューション

::: solution exr:mlib-guess-ten
```lean
#check add_comm
#check mul_assoc
#check add_zero
#check mul_zero
#check sub_self
#check lt_trans
#check le_antisymm
#check abs_nonneg
#check add_pos
#check lt_irrefl

example (a b : ℝ) (ha : 0 < a) (hb : 0 < b) : 0 < a + b := add_pos ha hb
```

10人全員の名前が存在します。そのうちの2人には驚きがあります。 `mul_assoc` は `a * b * c = a * (b * c)` と述べています。Leanは `a * b * c` を `(a * b) * c` として読み取るため、定理は左のグループから右のグループへ、与えられた事実からその逆になります。また、ピンの `add_pos` には、より一般的なステートメント `b < c → 0 < a → b < c + a` があります。与えられた事実はそのケース $b = 0$ であり、Leanがこのケースを統合によって見つけたので、`add_pos ha hb` がそれを証明します。
:::

::: solution exr:mlib-find-files
```lean
open Lean in
/-- The module that declares the constant `n`. -/
def F4.moduleOf (n : Name) : CoreM Name := do
  let env ← getEnv
  let some i := env.getModuleIdxFor? n | throwError "{n} is not imported"
  return env.header.moduleNames[i.toNat]!

#eval F4.moduleOf ``Finset.card
#eval F4.moduleOf ``Real.sqrt
#eval F4.moduleOf ``Matrix.det
#eval F4.moduleOf ``Nat.gcd
#eval F4.moduleOf ``ZMod
```

```text
`Mathlib.Data.Finset.Card
`Mathlib.Analysis.Real.Sqrt
`Mathlib.LinearAlgebra.Matrix.Determinant.Basic
`Init.Data.Nat.Gcd
`Mathlib.Data.ZMod.Defs
```

Mathlib は解析ツールを使用して実数の順序と完全性から平方根を定義するため、平方根は `Analysis` になります。 `Nat.gcd` は、Lean 自体の演算に必要なため、Lean 自体の `Init` にあります。
:::

::: solution exr:mlib-read-header
(a) `Mathlib.Algebra.Order.Ring.Lemmas`、`Mathlib.Data.Nat.Prime.Defs`、`Mathlib.Tactic.NormNum`、およびこれらがインポートするすべてのファイル。

(b) `B` は、ファイル自体のパブリック宣言と、`public import` でインポートする 2 つのファイルのパブリック宣言を使用できます。 `Mathlib.Tactic.NormNum` のプレーン インポートはこのファイルのみを提供するため、それを使用するには `B` 自体をインポートする必要があります。

(c) インポートの最大の深さより 1 つ多い: $55 + 1 = 56$。
:::

::: solution exr:mlib-dot-read
```lean
section

variable (a b c : ℝ) (h : a ≤ b) (h' : b ≤ c) (p : ℕ) (hp : p.Prime)

#check h.trans h'
#check h.antisymm
#check hp.two_le
#check hp.pos
#check p.succ

end
```

```text
LE.le.trans h h' : a ≤ c
LE.le.antisymm h : b ≤ a → a = b
Nat.Prime.two_le hp : 2 ≤ p
Nat.Prime.pos hp : 0 < p
p.succ : ℕ
```

`h.trans h'` は `LE.le.trans h h'`、`a ≤ c` の証明です。 `h.antisymm` は `LE.le.antisymm h` ですが、それでも `b ≤ a` の証明を待ってから、`a = b` を返します。 `hp.two_le`と`hp.pos`は`Nat.Prime.two_le hp`と`Nat.Prime.pos hp`です。 `p.succ` は番号 `Nat.succ p` で、Leanは `p.succ` として出力します。
:::

::: solution exr:mlib-names-to-statements
`mul_self_nonneg a : 0 ≤ a * a`。 `Nat.lt_succ_iff : m < n.succ ↔ m ≤ n`。 `neg_add_cancel a : -a + a = 0`。 `abs_sub_comm a b : |a - b| = |b - a|`。 `Nat.le_of_lt_succ : m < n.succ → m ≤ n`。それぞれは、セクション 5.5 以下の `#check` の出力と一致します。

```lean
#check abs_sub_comm
#check Nat.le_of_lt_succ
```

```text
abs_sub_comm.{u_1} {α : Type u_1} [Lattice α] [AddGroup α] (a b : α) : |a - b| = |b - a|
Nat.le_of_lt_succ {m n : ℕ} : m < n.succ → m ≤ n
```
:::

::: solution exr:mlib-import-chain
1 つのチェーンには 7 つのステップがあります。

```text
Mathlib.LinearAlgebra.Dimension.Finrank
→ Mathlib.LinearAlgebra.Dimension.Basic
→ Mathlib.Data.Set.Card
→ Mathlib.SetTheory.Cardinal.Finite
→ Mathlib.Data.ZMod.Defs
→ Mathlib.Data.Nat.ModEq
→ Mathlib.Data.Int.GCD
→ Mathlib.Order.Basic
```

これより短いチェーンはありません。最初のファイルからインポート グラフを検索すると、最小ステップ数として 7 が得られます。深さがあると、境界が弱くなります。 `Dimension.Finrank` の深さは 69 で、`Order.Basic` の深さは 20 です。各ステップは深さを少なくとも 1 つ下げます (@prop:mlib-depth) が、1 つのステップでそれ以上下げることができるため、深さ自体で 1 ステップのチェーンが可能になります。最長チェーンの長さの上限は 49 ステップです。
:::

::: solution exr:mlib-namespace-file
```lean
namespace F4.Seq

/-- The sum of the first n odd numbers. -/
def oddSum : ℕ → ℕ
  | 0 => 0
  | n + 1 => oddSum n + (2 * n + 1)

theorem oddSum_eq_sq (n : ℕ) : oddSum n = n ^ 2 := by
  induction n with
  | zero => rfl
  | succ n ih =>
    rw [oddSum, ih]
    ring

end F4.Seq

example : F4.Seq.oddSum 10 = 100 := F4.Seq.oddSum_eq_sq 10

open F4.Seq in
example : oddSum 7 = 49 := oddSum_eq_sq 7
```
:::

::: solution exr:mlib-section-variables
```lean
section

variable {α : Type*} [LinearOrder α] (a b c : α)

theorem F4.min_le_left' : min a b ≤ a := min_le_left a b

theorem F4.min_comm' : min a b = min b a := min_comm a b

theorem F4.max_le_iff' : max a b ≤ c ↔ a ≤ c ∧ b ≤ c := max_le_iff

end

#check F4.min_le_left'
#check F4.min_comm'
#check F4.max_le_iff'
```

```text
F4.min_le_left'.{u_1} {α : Type u_1} [LinearOrder α] (a b : α) : min a b ≤ a
F4.min_comm'.{u_1} {α : Type u_1} [LinearOrder α] (a b : α) : min a b = min b a
F4.max_le_iff'.{u_1} {α : Type u_1} [LinearOrder α] (a b c : α) : max a b ≤ c ↔ a ≤ c ∧ b ≤ c
```

最初の 2 つの定理は、ステートメントで使用されていないため、`c` ではなく、インスタンスの `α`、`a` および `b` を使用します。 3 番目は 3 つすべてを取得します。
:::

::: solution exr:mlib-lint-repair
欠点は4つあります。定義 `sq` には docstring がなく、`sq_pos` には未使用の引数 `m` があります。単純ルール `sq_add_zero` には左側 `sq (n + 0)` があり、これを `simp` が最初に `add_zero` によって `sq n` に書き換えます。そして、`n ≤ n * n` が $0$ を含む各自然数に対して成り立つため、`sq_le` には未使用の仮説 `h` があります。修復されたファイルは次のとおりです。 `#lint` のレポートは、これらのソリューションのファイルの宣言をすべてカウントします。

```lean
namespace F4

/-- The square of a natural number. -/
def sq (n : ℕ) : ℕ := n * n

theorem sq_pos (n : ℕ) (h : 0 < n) : 0 < sq n := by
  unfold sq
  exact Nat.mul_pos h h

@[simp] theorem sq_eq (n : ℕ) : sq n = n * n := rfl

theorem sq_le (n : ℕ) : n ≤ sq n := Nat.le_mul_self n

end F4

#lint only docBlame unusedArguments simpNF
```

```text
-- Found 0 errors in 10 declarations (plus 8 automatically generated ones) in the current file with 3 linters


-- All linting checks passed!
```
:::

::: solution exr:mlib-folder-count
`NumberTheory` には 254 個のファイルと 79,557 行がピンにあります。定理をカウントするには、フィールド `Theorems` から `File` を追加し、`Read` で `theorem ` または `lemma ` で始まる行数に設定し、それを `Folders` で合計します。少なくとも 40 個のファイルを含むフォルダーの中で、1,000 行あたりの定理行が最も多いのは、`SetTheory` (126)、`Basic` (113)、`Data` (111)、`Order` (103)、および `Logic` (95) です。これらのフォルダーには、基本的なオブジェクトに関する短い補題が多数含まれています。最も少ないのは `Tactic` (16) と `CategoryTheory` (45) で、そのファイルにはプログラムと長い構造が保持されています。

`theorem` で始まる行は、すべての場合において定理ではありません。定理は 1 行の `protected theorem`、`private theorem`、または `@[simp] theorem` で始まる場合がありますが、これらは欠落します。属性 `to_additive` は、1 行から 2 番目の定理を作成します。また、コメント内の行は単語で始めることができます。
:::

::: solution exr:mlib-rename
`positive_product` は `mul_pos` です。 `SquareNonneg` は、`snake_case` の `a * a` の言葉を含む `mul_self_nonneg` です。 `le_from_lt` は `le_of_lt` です。 `prime_ge_2` は `Nat.Prime.two_le` であり、その仮説の名前空間には `ge` の代わりに `le` が含まれています。 4つとも存在します。 `two_times` の場合、左側は `n + n` なので、名前は `add_self` で始まります。 Mathlib にはこの形式はありません。`two_mul : 2 * n = n + n` と記述されており、証明では `(two_mul n).symm` を使用するか、`← two_mul` で書き換えられます。
:::

::: solution exr:mlib-reverse-closure
各エッジを反転する: 各ファイルからそれをインポートするファイルへのマップを作成します。次に、$b$ から反転エッジを介した幅優先検索で、$b$ を直接インポートする、または他のファイルを介してインポートする各ファイルを訪問します。カウントは、訪問されたファイルの数であり、$b$ は除外されます。 `tiny` では、`Mathlib.Logic.Basic` のカウントは 3、`Mathlib.Order.Basic` および `Mathlib.Algebra.Group` のカウントは 1、`Mathlib.Algebra.Order` のカウントは 0 です。テキストにあるように、ピンで検索すると 7933 と 1673 が得られます。

ファイルを変更すると、その上にある各ファイルが再度コンパイルされるため、変更のコストは数に応じて増加します。ファイルの深さは、その下にあるチェーンを測定します。チェーンはその前にコンパイルする必要があり、ファイルが変更されてもその作業はやり直されません。ファイル `Order.Basic` の深さは 20、カウントは 7933 です。最も深いファイル (深さ 178) のカウントは 0 です。
:::

::: solution exr:mlib-depth-proof
(a) 任意の頂点から開始し、できる限り長くエッジをたどります。グラフにはサイクルがないため、頂点が 2 回来ることはないため、ウォークは頂点の数よりも少ないステップの後で、エッジのない頂点で終了します。

(b) 頂点の数に関する帰納法による。 (a) から、エッジのない頂点 $v$ を最初に配置します。 $v$ のないグラフにはサイクルがないため、帰納法によりその頂点はそのようなリストを持ちます。 $v$ の後に置きます。グラフ全体の各エッジは、小さい方のグラフ内にあり、後から前に進むか、最初に来る $v$ で終了します。 $v$ で始まるエッジはありません。

(c) 深さを増加させながら、1 つの深さ内で任意の順序で頂点をリストします。 @prop:mlib-depth では、エッジ $a \to b$ には $\operatorname{depth}(a) > \operatorname{depth}(b)$ があるため、$a$ は $b$ よりも後になります。ファイルを次の順序でコンパイルします。各ファイルは、インポートするすべてのファイルの後に配置されます。
:::

::: solution exr:mlib-one-library
1 つのライブラリに 2 つの理由があります。まず、部分が適合します。群に関する定理は、それを使用する環に関する定理と同じ定義で記述されているため、プロジェクト間で翻訳する必要はありません。 2020年の論文には、著者らは「プロジェクトを相互に、また mathlib 自体と統合した」と記載されています ([@mathlib2020])。次に、基本定義の変更は 1 つのプル リクエストで 1 回行われ、CI は破損した各ファイルを一度に表示するため、ライブラリ全体が一緒に移動します。

コストは2つ。まず、build: 7933 ファイルは `Order.Basic` に依存しており、そこに変更を加えるとライブラリのほぼ全体が再度コンパイルされるため、下位ファイルへの変更には注意とレビューが必要です。 2 番目に、レビューです。一度に約 1500 のプル リクエストがオープンされており、それぞれがその分野のレビュアーを待っています。別のプロジェクトは誰も待ちません。平均深さ 77.7 のインポート グラフの長いチェーンは、領域が相互に依存していることを示しています。これは、一度に 1 つのライブラリの利益とコストです。
:::

::: solution exr:mlib-port
翻訳されたファイルはファイルに対してコンパイルする必要があるため、ファイルはインポートした後でのみ移植できます。したがって、ポートは深さ 0 からインポート グラフを上に進み、各時点でインポートできるファイルはインポートがすべて完了したファイルでした。深さによって、これがどれだけ速く進むことができるかが決まります。深さ $d$ のファイルは、その下にある $d$ ファイルのチェーンを待機するため、人数に関係なく、最も長いチェーンによって時間の下限が設定されます。 @fig:mlib-import-depth の広い中央で多くの人が一度に作業でき、深い深さのファイルがそのチェーンを待っていました。

Lean 4 は、新しいケースの慣例をもたらしました。 mathlib3 では、すべての名前は `snake_case` でした。素数は `nat.prime`、定理は `nat.prime.two_le` でした。 Mathlib 4 では、型と命題が `UpperCamelCase` にあり、名前空間がそれに続くため、名前は `Nat.Prime` と `Nat.Prime.two_le` になります。
:::
