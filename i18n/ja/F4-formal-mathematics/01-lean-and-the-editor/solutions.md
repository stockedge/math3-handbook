---
title: ソリューション
---

## 小切手の答え

::: answer chk:ide-install
1. `elan` は最下層そのものです。 `lake build` はツールチェーンから Lake を実行し、Mathlib に対してプロジェクトをチェックするため、4 つのレイヤーすべてが使用されます。 `lean --version` は、elan が選択したツールチェーンを実行し、そのバージョンを出力します。
2. ファイルを閉じて、「フォルダーを開く」でプロジェクトのフォルダー（`lakefile.toml`のフォルダー）を開きます。次に、フォルダーのファイルのリストから `Basic.lean` を開きます。
3. たとえば、Lean と Mathlib のバージョンを選択し、相互にインポートして `lake build` でビルドする多くのファイルのプロジェクトを保持し、インターネットに接続せずに作業します。
:::

::: answer chk:ide-file
1. `ℕ` では $3 - 5$ の差が $0$ であるため、`#eval (3 : ℕ) - 5 + 5` は `5` を出力します。 `#eval (3 : ℤ) - 5 + 5` は `3` を出力します。
2. `def` および `theorem` は名前を追加します。 `example` はステートメントとその証明をチェックしますが、名前は追加しません。 `#check`、`#eval`、`#print` は質問のみです。
3. `\forall x \in s, x \le 3`、各略語の後にスペースを入れます。エディターはそれを `∀ x ∈ s, x ≤ 3` に変換します。
:::

::: answer chk:ide-infoview
1. 変数は、`ℝ` タイプの `x` および `y` です。仮説は `hx` と `hxy` です。ターゲットは`0 < y`です。
2. 仮説 `hm` は、`m = r + r` を持つ数字 `r` があると述べています。 `obtain` の後に、コンテキストには `a` という数値と方程式 `ha` が含まれます。これらは、`hm` が言ったことをすべて、`rw` が使用できる形式で示しています。
3. 2ゴール。 Lean は `p ∧ q ∧ r` を `p ∧ (q ∧ r)` として読み取るため、ターゲットは `p` と `q ∧ r` になります。 2点目の`constructor`が再びゴールを分割した。
:::

::: answer chk:ide-errors
1. (i) タイプの不一致: `Nat.le_refl 3` は `3 ≤ 3` を証明し、`2 ≤ 3` が予期されます。 (ii) 不明な識別子、`add_zeroo`。名前は`add_zero`です。 (iii) 未解決のゴール: `left` はゴール `p` を離れますが、それを証明するものは何もありません。 `left` の後に `exact hp` を追加します。
2. 12 行目、最初のエラー。このエラーが原因で後でエラーが発生する可能性がありますが、12 行目が修正されるとエラーは解消される可能性があります。
3. `main` の証明では、直接または他の定理を通じて、`sorry` を含む宣言が使用されます。 `main` が使用する定理に対して `#print axioms` を実行し、警告のある宣言まで `sorryAx` をリストした定理に従います。プロジェクトのファイルで `sorry` という単語を検索すると、それも見つかります。
:::

::: answer chk:ide-project
1. `lakefile.toml` のタグ `rev` と `lean-toolchain` のツールチェーンを変更します。 `lake update` の後、Lake は新しい `lake-manifest.json` を書き込みます。
2. `import MyProject.Sets.Basic`。
3. コマンド `lake exe cache get`。Mathlib のコンパイルされたファイルをダウンロードします。
:::

::: answer chk:ide-help
1. ドキュメントには最新の Mathlib が示されています。補題は、プロジェクトのバージョンよりも新しい場合もあれば、バージョンにまだ付いていない新しい名前を付けることもできます。 (3 番目の理由: サイトの名前は名前空間内にありますが、名前空間を使用せずにそれを記述しました。)
2. `#help tactic linarith`。 `linarith` という単語の上にマウスを置くと、同じ docstring が表示されます。
3. 定義を例にコピーするか、同じ問題を示す Mathlib の定義に置き換えます。この例は、`import Mathlib` のみを含む空のファイルで動作する必要があります。
:::

## ソリューション

::: hint exr:ide-first-run
Lean計算は、任意のサイズの自然数を使用して計算します。
:::

::: solution exr:ide-first-run
インフォビューには、以下の 4 つの回答が各行に 1 つずつ表示されます。

```text
4
1267650600228229401496703205376
2 ^ 100 : ℕ
"Lean 4"
```

数値 `2 ^ 100` の型は `ℕ` であり、Lean は必要な桁数の自然数を格納します。したがって、`#eval` は、電卓のように固定桁数に四捨五入された値ではなく、正確な値を計算します。 `#check` 行は型を指定しますが、計算は行いません。最後の行は 3 つの文字列を結合します。
:::

::: hint exr:ide-type-symbols
2 つのギリシャ文字は、`\e` (または `\epsilon`) と `\de` (または `\delta`) です。 `⁻¹` の逆は `\-1` です。
:::

::: solution exr:ide-type-symbols
12 のシンボルは、`→` (`\to`)、`ℝ` (`\R`)、`↦` (`\mapsto`)、`∀` (`\forall`)、`ε` (`\e`)、`∃` (`\exists`)、`δ` です。 (`\de`)、`ℕ` (`\N`)、`∩` (`\cap`)、`⊆` (`\sub`)、`∪` (`\cup`)、`⁻¹` (`\-1`)。 Lean は以下のように 3 つの行の種類を出力します。

```text
fun f a => ∀ ε > 0, ∃ δ > 0, ∀ (x : ℝ), |x - a| < δ → |f x - f a| < ε : (ℝ → ℝ) → ℝ → Prop
∀ (s t : Set ℕ), s ∩ t ⊆ s ∪ t : Prop
fun x => x⁻¹ : ℝ → ℝ
```

最初の行を言葉で表すと、すべての $\varepsilon > 0$ に対して $\delta > 0$ があり、$|x - a| < \delta$ を持つ各 $x$ には $|f(x) - f(a)| < \varepsilon$ があります。これは、$f$ が $a$ で連続しているという記述です。 `#check` は、このステートメントに $f$ および $a$ を受け取る関数のタイプ (`Prop` への関数) を与えます。
:::

::: solution exr:ide-predict
Lean は以下の行を出力します。

```text
3
7 / 2
1
2
3
1 < 2 : Prop
```

`ℕ` の除算は切り捨てなので、$7 / 2 = 3$ になります。 `ℚ` では正確であり、Lean は分数 $7/2$ を `7 / 2` として出力します。符号 `%` は剰余であり、`ℤ` では剰余が負になることはありません ($-7 = 3 \cdot (-3) + 2$)。 `ℕ`、$2 - 3 = 0$ では、5 行目は $0 + 3 = 3$ になります。最後の行はステートメントであるため、そのタイプは `Prop` です。
:::

::: solution exr:ide-goal-steps
目標は以下のように変化します。

1. 最初の行の前では、コンテキストは `a b c : ℕ`、`h1 : a ∣ b`、および `h2 : b ∣ c` で、ターゲットは `a ∣ c` です。
2. 最初の `obtain` は、`h1` の代わりに `k : ℕ` と `hk : b = a * k` を置きます。
3. 2 番目の `obtain` は、`h2` の代わりに `l : ℕ` と `hl : c = b * l` を置きます。
4. `use k * l` の後のターゲットは `c = a * (k * l)` で、ゴールの名前は `case h` になります。
5. `rw [hl, hk]` の後のターゲットは `a * k * l = a * (k * l)` です。その後、`ring` がそれを閉じ、ゴールは残りません。
:::

::: hint exr:ide-fix-five
3の仮説は変更しなければならない部分です。 5では方陣としては戦術が弱すぎる。
:::

::: solution exr:ide-fix-five
1. 型の不一致: `hab` は `a < b` を証明し、`a ≤ b` が予期されます。 `hab.le`を使用してください。
2. 不明な識別子: 補題は `mul_add` です。
3. 失敗した戦術: ターゲット `x = 5` には、`rw [h]` が探す `x + 0` がありません。まず `h` を単純化します。`rw [add_zero] at h` は `x = 5` に変わります。
4. 未解決のゴール: `constructor` は 2 ゴールを決めましたが、`exact hq` は最初のゴールのみを決めました。 2番目を`exact hp`で証明してください。
5. 失敗した戦術: `linarith` は線形ファクトのみを使用し、$x \geq 2$ を使用して $x^2$ をバインドすることはできません。その主張は真実です。戦術 `nlinarith` は仮説を掛け合わせ、$(x - 2)(x - 2) \geq 0$ で証拠を見つけます。

```lean
example (a b : ℝ) (hab : a < b) : a ≤ b := hab.le

example (a b c : ℕ) : a * (b + c) = a * b + a * c := mul_add a b c

example (x : ℕ) (h : x + 0 = 5) : x = 5 := by
  rw [add_zero] at h
  exact h

example (p q : Prop) (hp : p) (hq : q) : q ∧ p := by
  constructor
  · exact hq
  · exact hp

example (x : ℝ) (hx : 2 ≤ x) : 4 ≤ x ^ 2 := by
  nlinarith
```
:::

::: solution exr:ide-sorry-hunt
`t1` のみに `sorry` という単語が含まれるため、`t1` のみが警告を受けます。定理 `t2` は `t1` を使用し、`t4` は `t2` を使用するため、どちらも `sorryAx` に依存します。定理 `t3` はそうではなく、その証明では公理がまったく使用されません。

```text
warning: declaration uses `sorry`
't2' depends on axioms: [sorryAx]
't3' does not depend on any axioms
't4' depends on axioms: [sorryAx]
```

Mathlib には補題 `Nat.le_mul_self` があり、`exact?` はこれを見つけます。これにより、`sorryAx` は残りません。

```lean
theorem t1' (n : ℕ) : n ≤ n * n := Nat.le_mul_self n
```
:::

::: solution exr:ide-bullets
各 `constructor` は 2 つのゴールを作成し、各ゴールにはドットが付きます。 2 番目のドットには、2 番目の `constructor` とその 2 つの目標が含まれており、1 レベル深いです。

```lean
example (p q r : Prop) (hp : p) (hq : q) (hr : r) : p ∧ (q ∧ r) := by
  constructor
  · exact hp
  · constructor
    · exact hq
    · exact hr
```
:::

::: solution exr:ide-mwe
定義 `u` と定理 `u_pos` は失敗には関与しません。失敗は、`linarith` が自然数 $y$ に対して $y \leq y^2$ を証明できず、`u n` がそのような数であることです。したがって、3 行のファイルには、独自の定義がない同じエラーが表示されます。

ファイルには `import Mathlib` という行があり、その下に `example (x : ℕ) : x ≤ x ^ 2 := by linarith` があります。メッセージは以下の通りです。

```text
linarith failed to find a contradiction
x : ℕ
a✝ : x ^ 2 < x
⊢ False
failed
```

@pit:ide-false-claim の戦術 `nlinarith` がそれを証明し、補題 `Nat.le_self_pow` も同様に証明します。これは、$n \neq 0$ の $a \leq a^n$ を示します。

```lean
example (x : ℕ) : x ≤ x ^ 2 := by
  nlinarith

example (x : ℕ) : x ≤ x ^ 2 := Nat.le_self_pow two_ne_zero x
```
:::

::: solution exr:ide-read-docs
Lean は以下の 3 つのステートメントを出力します。

```text
@Finset.sum_range_succ : ∀ {M : Type u_1} [inst : AddCommMonoid M] (f : ℕ → M) (n : ℕ),
  ∑ x ∈ Finset.range (n + 1), f x = ∑ x ∈ Finset.range n, f x + f n
@Nat.lt_two_pow_self : ∀ {n : ℕ}, n < 2 ^ n
@Nat.lt_add_one_of_le : ∀ {n m : ℕ}, n ≤ m → n < m + 1
```

言い換えると、$\{0, \dots, n\}$ の $x$ に対する $f(x)$ の合計は、$\{0, \dots, n - 1\}$ に $f(n)$ を加えた合計になります。各自然数 $n$ は $2^n$ より小さいです。 $a \leq b$の場合は$a < b + 1$。最初の補題はモジュール `Mathlib.Algebra.BigOperators.Group.Finset.Basic`、ファイル `Mathlib/Algebra/BigOperators/Group/Finset/Basic.lean` にあります。
:::

::: solution exr:ide-project
ファイル `MyProject/Odd.lean`:

```lean
def oddSum (n : ℕ) : ℕ := ∑ i ∈ Finset.range n, (2 * i + 1)

theorem oddSum_eq (n : ℕ) : oddSum n = n ^ 2 := by
  induction n with
  | zero => simp [oddSum]
  | succ k ih =>
    rw [oddSum, Finset.sum_range_succ, ← oddSum, ih]
    ring
```

`import Mathlib`で始まります。ファイル `MyProject/OddUse.lean` は `import MyProject.Odd` で始まり、以下の定理が保持されています。

```lean
theorem oddSum_hundred : oddSum 100 = 10000 := by
  rw [oddSum_eq]
  norm_num
```

ファイル `MyProject.lean` には、`import MyProject.Odd` および `import MyProject.OddUse` の行があります。 `Odd.lean` が `MyProject.OddUse` もインポートする場合、2 つのファイルは相互にインポートし、インポートのサイクルを指定するエラーが発生して Lake が停止します。ファイルはその前にチェックされたもののみを使用できるため、インポートには順序が必要です。
:::

::: hint exr:ide-twice-sum
`n` の誘導。このステップでは、`Finset.sum_range_succ` が最後の項を分割し、`mul_add` がそれを乗算して、`ih` と `ring` が終了します。
:::

::: solution exr:ide-twice-sum
```lean
example (n : ℕ) : 2 * ∑ i ∈ Finset.range (n + 1), i = n * (n + 1) := by
  induction n with
  | zero => simp
  | succ k ih =>
    rw [Finset.sum_range_succ, mul_add, ih]
    ring
```

`ℕ` の除算は切り捨てられるため、ステートメントには因数 2 が含まれます。 $n(n + 1)$ は偶数であるため、$n(n + 1) / 2$ の形式も真ですが、証明の各ステップで丸めを処理する必要があります。因数 2 の形式には `ring` のみが必要です。
:::

::: solution exr:ide-source
補題はファイル `Mathlib/Algebra/BigOperators/Group/Finset/Basic.lean` にあります。エディターは定理 `prod_range_succ` を示します。これは、$\{0, \dots, n\}$ の積は $\{0, \dots, n - 1\}$ と $f(n)$ の積であることを示しています。その上の行は `@[to_additive]` です。この属性は、各積が合計に変換され、各 `*` が `+` に変換される、最初の定理から 2 番目の定理を作成します。その定理は `Finset.sum_range_succ` です。したがって、合計バージョンには独自のソースがなく、クリックすると製品バージョンに移動します。第 5 章では、`to_additive` について詳しく説明します。

その前の定理は `prod_range_succ_comm` で、積の前の $f(n)$ と同じステートメントです。ファイルの先頭にある docstring には「大きな演算子」というタイトルがあり、このファイルは `Finset` によってインデックス付けされた積と和に関する定理を証明していると書かれています。
:::

::: solution exr:ide-release-notes
答えは、選択したバージョンによって異なります。メモの各項目について、以前は機能していたファイルが今後失敗する可能性があるかどうかを尋ねます。ファイルを破損する可能性がある項目は 4 種類あります。それらは、名前が変更または削除された宣言、結果が変更された戦術 (`simp` が使用する補題のように)、デフォルトが変更されたオプション、および構文の変更です。新しい機能自体は何も破壊しません。

ユーザーは新しいバージョンで `lake build` を見つけます。名前を変更した宣言には、多くの場合、最初に非推奨のエイリアスがあり、そのエイリアスの警告によって新しい名前が付けられます。変更された戦術は、それを使用したラインで失敗した戦術または未解決の目標を与えます。

古い名前や古い動作を維持するには手間がかかり、デザインの改善が妨げられます。 Lean 4 は Lean 3 [@demoura2021] の構文を維持しておらず、Mathlib のすべてを移行する必要がありました。そのため、コミュニティは各変更を非推奨とメモとともに可視化し、各プロジェクトがいつ移行するかを選択します。
:::
