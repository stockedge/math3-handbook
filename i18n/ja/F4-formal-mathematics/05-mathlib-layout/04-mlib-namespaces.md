---
title: 名前空間とドット表記
---

Mathlib の完全名は、`LinearMap.finrank_range_add_finrank_ker`、`Nat.Prime.two_le` と長いです。このような名前の最初の部分は、宣言の内容を示します。Lean には、名前空間、コマンド `open`、ドット表記という、これらを省略できる 3 つのツールがあります。

## 名前空間

::: definition def:mlib-namespace (Namespace) {lean="none: a part of the names of Lean, not a declaration"}
**名前空間** は名前の接頭辞です。 `namespace N` と `end N` の間では、宣言 `x` はフルネーム `N.x` を取得し、`N.y` 形式の名前は `y` と書くことができます。
:::

ネームスペースはネストできます。`Nat.Prime.two_le` は、ネームスペース `Nat` にあるネームスペース `Nat.Prime` 内の宣言 `two_le` です。ドットを含む名前は名前空間の外でも宣言できます。`theorem Nat.foo` は `Nat` で `foo` を宣言します。この本では、Mathlib の名前と衝突しないように、独自の宣言を `F4` 名前空間に置きます。

```lean
namespace F4

/-- Twice a natural number. -/
def double (n : ℕ) : ℕ := 2 * n

theorem double_add (m n : ℕ) : double (m + n) = double m + double n := by
  unfold double
  ring

#check double_add

end F4

#check F4.double_add
```

```text
F4.double_add (m n : ℕ) : double (m + n) = double m + double n
F4.double_add (m n : ℕ) : F4.double (m + n) = F4.double m + F4.double n
```

名前空間内で、Lean は `double` を出力し、`double_add` を受け入れます。外部ではフルネームが必要です。名前空間内の名前は、名前空間の外側の名前を隠すことができます。 Mathlib にはプレオーダーごとに `lt_irrefl` があり、`F4` で宣言された `lt_irrefl` はそれを `F4` 内に隠します。接頭辞 `_root_` は外側の名前を示します。

```lean
namespace F4

theorem lt_irrefl (n : ℕ) : ¬ n < n := Nat.lt_irrefl n

#check lt_irrefl
#check _root_.lt_irrefl

end F4
```

```text
F4.lt_irrefl (n : ℕ) : ¬n < n
_root_.lt_irrefl.{u_1} {α : Type u_1} [Preorder α] (a : α) : ¬a < a
```

## ネームスペースを開く

コマンド `open N` を使用すると、セクションまたはファイルの終わりまで、プレフィックスなしで `N` の名前を記述することができます。形式 `open N in` は次のコマンドのみに作用し、`open N (x y)` は名前 `x` と `y` のみを開きます。ネームスペースには、開いているときにのみ機能する表記法やインスタンスを保持することもできます。これらは *スコープ付き* です。 `Real.pi` のシンボル `π` は、`Real` ではスコープ表記であり、`open scoped Real` は名前を開かずに表記をオンにします。

```lean
open F4 in
#check double_add

open Nat (succ_le_iff) in
#check succ_le_iff

open scoped Real in
#check π
```

```text
F4.double_add (m n : ℕ) : double (m + n) = double m + double n
Nat.succ_le_iff {m n : ℕ} : m.succ ≤ n ↔ m < n
π : ℝ
```

自分のファイルでいくつかの名前空間を開きます。 2 つの開いた名前空間が同じ短縮名を保持できますが、その場合、短縮名があいまいになります。

## セクションと変数

`section` と `end` は、その中のコマンドの効果を制限します。`open`、`variable`、およびオプションは `end` まで動作します。コマンド `variable` は、このセクションのすべての定理に対して引数を 1 回宣言します。定理は、そのステートメントまたはその証明で使用される変数を、同じ順序で同じ括弧付きの引数として受け取ります。

```lean
section

variable {α : Type*} [LinearOrder α] (a b : α)

theorem F4.max_comm' : max a b = max b a := max_comm a b

end

#check F4.max_comm'
```

```text
F4.max_comm'.{u_1} {α : Type u_1} [LinearOrder α] (a b : α) : max a b = max b a
```

Mathlib はほぼすべてのファイルで `variable` を使用するため、定理のソース行はそのステートメントの一部を隠します。すべてを表示するには、`#check` を使用してください。

## ドット表記

::: definition def:mlib-dot-notation (Dot notation) {lean="none: a rule of the elaborator, not a declaration"}
`e` を、展開後の型が定数 `C` の `C a₁ a₂ ... aₖ` の形式を持つ項であるとします。次に、`e.f` は `C.f` を表します。`e` は、先頭が `C` であるタイプの `C.f` の最初の明示的な引数として指定されます。これは*ドット表記*です。
:::

`a < b` の証明 `h` の型は `LT.lt a b` であるため、`h.le` は `LT.lt.le h`、`h.trans h'` は `LT.lt.trans h h'` になります。線形マップ `f : V →ₗ[ℝ] W` のタイプは `LinearMap (RingHom.id ℝ) V W` であるため、`f.ker` は `LinearMap.ker f` になります。 @fig:mlib-dot-notation は 2 つのステップを示しています。

::: figure fig:mlib-dot-notation {fig=f4-mlib-dot-notation width=0.9}
Lean がドット表記を読み取る方法。これは、ドットの前にある用語の型の先頭を取得し、ドットの後に名前を追加し、その用語を引数として置きます。以下の `rfl` で終わる例では、両方の結果をチェックします。
:::

```lean
section

variable (a b c : ℕ) (h : a < b) (h' : b < c)

#check h.le
#check h.trans h'
example : h.trans h' = LT.lt.trans h h' := rfl

end

section

variable {V W : Type} [AddCommGroup V] [Module ℝ V] [AddCommGroup W] [Module ℝ W]
variable (f : V →ₗ[ℝ] W)

#check f.ker
example : f.ker = LinearMap.ker f := rfl

end
```

```text
LT.lt.le h : a ≤ b
LT.lt.trans h h' : a < c
f.ker : Submodule ℝ V
```

Lean は、`h.le` を `LT.lt.le h` (精緻な形式) として印刷しますが、`f.ker` をドットで印刷し直します。 `rfl` の証明は、表記の意味によって成り立ちます。つまり、両側は同じ用語です。 Mathlib では、`LT.lt.le` は `le_of_lt` のエイリアスであり、次の行によって `Mathlib/Order/Basic.lean` で宣言されます。

```text
@[to_dual self] alias LT.lt.le := le_of_lt
```

したがって、`h.le` と `le_of_lt h` は同じ証明です。

::: proposition prop:mlib-dot-notation (`h.le` is `le_of_lt h`)
`a b` を予約注文の要素、`h : a < b` とします。次に、`h.le` は `le_of_lt h` という用語になります。
:::

::: proof
@def:mlib-dot-notation により、`h` のタイプは `LT.lt a b`、ヘッドが `LT.lt` であるため、`h.le` は `LT.lt.le h` になります。エイリアスは同じ宣言の 2 番目の名前です。`LT.lt.le` は `le_of_lt` に展開されます。したがって、`h.le` は `le_of_lt h` に展開されます。
:::

```lean
example {α : Type*} [Preorder α] {a b : α} (h : a < b) : h.le = le_of_lt h := rfl
```

ここで、`rfl` は、証明の無関係性 (@prop:typ-proof-irrelevance) により、`a ≤ b` の任意の 2 つの証明にも当てはまります。したがって、この例では、命題が示すよりも少ないチェックが行われます。上記の出力 `LT.lt.le h` は、最初のステップを示しています。この形式のエイリアスにより、順序の一般的な補題に対してドット表記が機能します。証明 `h : a ≤ b` の型は `LE.le a b` であるため、`h.trans_lt h'` は `lt_of_le_of_lt` の別名である `LE.le.trans_lt h h'` になります。名前は `h` のタイプを示し、`h` の後のドットにより一般名の検索が省略されます。

```lean
example (a b c : ℝ) (h : a ≤ b) (h' : b < c) : a < c := h.trans_lt h'
example (a b c : ℝ) (h : a ≤ b) (h' : b < c) : a < c := lt_of_le_of_lt h h'
example (p : ℕ) (hp : p.Prime) : 2 ≤ p := hp.two_le
example (n : ℕ) : n.succ ≤ n + 1 := le_refl n.succ
```

最後の 2 行は、証明ではない用語のドット表記を示しています。 `p` のタイプは `ℕ` (`Nat`) であるため、`p.Prime` は `Nat.Prime p` です。また、`hp` のタイプは `Nat.Prime p` であるため、`hp.two_le` は `Nat.Prime.two_le hp` になります。

::: check chk:mlib-namespaces
1. 名前空間 `F4` では、`double` という名前は何を意味しますか?また、その名前空間の外に同じ名前を記述するにはどうすればよいですか?
2. `hf : Function.Injective f` にしましょう。 `hf.comp hg` は何の略ですか?
3. `h.trans h'` に `lt_trans` という名前が必要ないのはなぜですか?
:::
