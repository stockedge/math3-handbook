---
title: 有限集合
---

`Set α` の項は述語であり、Lean は述語の要素をカウントできません。数えたり合計したりするために、Mathlib は集合の 2 番目の概念、つまり要素によって与えられる有限集合を使用します。このセクションでは、その概念、有限型の型クラス、および F1、@cor:card-pigeonhole の鳩の穴の原理を示します。

## フィンセット

::: definition def:sfq-finset (Finset) {lean="none: the structure Finset of Mathlib, printed below"}
タイプ `α` の場合、**finset** `s : Finset α` は、要素が 2 回ない `α` の要素のマルチセットです。マルチセットは、エントリの順序までのリストです。
:::

```lean
#print Finset
#print Multiset
```

```text
structure Finset.{u_3} (α : Type u_3) : Type u_3
number of parameters: 1
fields:
  Finset.val : Multiset α
  Finset.nodup : self.val.Nodup
constructor:
  Finset.mk.{u_3} {α : Type u_3} (val : Multiset α) (nodup : val.Nodup) : Finset α
def Multiset.{u} : Type u → Type u :=
fun α => Quotient (List.isSetoid α)
```

したがって、フィンセットは 2 つのステップで構築されます。 `[3, 1, 4]` などのリストには順序があります。タイプ `Multiset α` はリストの商です。2 つのリストは、一方が他方の順列である場合に同じマルチセットを与えます。 8.6 節では商について説明します。この場合、finset は繰り返しがないことが証明されたマルチセットになります。 @fig:sfq-finset は 2 つのステップを示しています。

::: figure fig:sfq-finset {fig=f4-sfq-finset width=1.0}
リストからフィンセットまで。リスト `[3, 1, 4]`、`[1, 4, 3]`、および `[4, 3, 1]` は相互に順列であるため、1 つのマルチセットと 1 つのフィンセット `{3, 1, 4}` を与えます。リスト `[3, 1, 3]` はエントリを繰り返しますが、フィンセットはありません。下: フィンセットの合計はリストのいずれかを折りたたんだもので、すべての次数は 8 になります。
:::

フィンセットはデータであるため、Leanはそれを使用して計算します。

```lean
#eval ({1, 2, 2, 3} : Finset ℕ)
#eval ({1, 2, 2, 3} : Finset ℕ).card
#eval Finset.range 5
#eval ∑ i ∈ Finset.range 5, i
#eval (Finset.range 10).filter (fun n => n % 3 = 0)
```

```text
{1, 2, 3}
3
{0, 1, 2, 3, 4}
10
{0, 3, 6, 9}
```

表記 `{1, 2, 2, 3}` は要素を一度に 1 つずつ挿入し、2 番目の `2` は何も変更しません。 `Finset.range n` は `0`、...、`n - 1` を保持します。合計 `∑ i ∈ s, f i` は、要素を介した `+` の折り畳みであり、`+` は結合的かつ可換であるため、結果は順序に依存しません。フィンセットの等価性は、`α` の等価性が次の場合に決定可能です。

```lean
example : ({1, 2, 3} : Finset ℕ) = {3, 2, 1} := by decide
example : (2 : ℕ) ∈ ({1, 2, 3} : Finset ℕ) := by decide
```

## 帰納法による合計

補題 `Finset.sum_range_succ` は、`range (n + 1)` の合計の最後の項を分割します。これを使用すると、F1、第 7 章のように、帰納法によって合計の公式が証明されます。 以下は、除算のない形式の $0 + 1 + \dots + n$ の合計です。

```lean
open Finset in
theorem F4.gauss (n : ℕ) : 2 * ∑ i ∈ range (n + 1), i = n * (n + 1) := by
  induction n with
  | zero => simp
  | succ n ih =>
    rw [sum_range_succ, mul_add, ih]
    ring
```

書き換えにより目標は `n * (n + 1) + 2 * (n + 1) = (n + 1) * (n + 1 + 1)` に変わり、`ring` がそれを証明します。因数 2 により、`ℕ` のステートメントは除算されなくなり、`/` は切り捨てられます。

## 有限型と有限集合

有限数の項を持つ型は、クラス `Fintype` のインスタンスです。インスタンスは、各用語が含まれていることの証明とともに、すべての用語のフィンセット `Finset.univ` を保持します。 `Fintype.card α` はそのフィンセットのサイズになります。

```lean
#eval (Finset.univ : Finset Bool)
example : Fintype.card Bool = 2 := rfl
example (n : ℕ) : Fintype.card (Fin n) = n := Fintype.card_fin n
```

```text
{true, false}
```

用語 `s : Set α` の場合、ステートメント `s.Finite` は、`s` には要素のリストがなくても、有限の数の要素があることを示します。 `s.Finite` の証明により、`Set.Finite.toFinset` によるフィンセットとサイズが得られます。

```lean
example : (Set.finite_lt_nat 10).toFinset = Finset.range 10 := by
  ext
  simp
example : (Set.finite_lt_nat 10).toFinset.card = 10 := by simp
example : (Set.univ : Set ℕ).Infinite := Set.infinite_univ
```

したがって、Mathlib には、F1 が有限集合を呼ぶという 3 つの概念があります。データを持つクラスである有限型。 `Set.Finite`の証明付きセット。計算と合計には finset を使用し、すでに述語になっているセットに関するステートメントには `Set.Finite` を使用します。 F1 の @def:finite-set は、$\{1, \dots, n\}$ と全単射の場合、集合は有限であると言います。 Mathlib では、型の同じ事実は、`Equiv` と `Fin n` です。

## 鳩の穴の原理

::: proposition prop:sfq-pigeonhole (フィンセット用の鳩穴)
`s : Finset α` と `t : Finset β` を `t.card < s.card` に設定し、`f : α → β` に `s` の各要素を `t` に送信させます。次に、`s` に `f x = f y` の `x ≠ y` があります。
:::

::: proof
`f` が `s` に対して単射的である場合、`s` のイメージには `s.card` 要素が含まれ、すべて `t` 内にあるため、`s.card ≤ t.card` になります。 F1の@cor:card-pigeonholeです。 Mathlib では、ステートメントは `Finset.exists_ne_map_eq_of_card_lt_of_maps_to` です。 ∎
:::

ここでは余りの使い方を説明します。 5 つの自然数のうち、剰余が 4 つあるため、2 つの剰余は 4 を法として同じになります。

```lean
open Finset in
example (s : Finset ℕ) (hs : s.card = 5) :
    ∃ x ∈ s, ∃ y ∈ s, x ≠ y ∧ x % 4 = y % 4 := by
  have hc : (range 4).card < s.card := by simp [hs]
  have hmap : ∀ a ∈ s, a % 4 ∈ range 4 := by
    intro a _
    exact mem_range.2 (Nat.mod_lt a (by norm_num))
  exact exists_ne_map_eq_of_card_lt_of_maps_to hc hmap
```

この証明により、補題に必要な 2 つの事実が得られます。つまり、穴のフィンセット `range 4` は `s` より小さく、`s` の各要素は穴に入ります。有限型の場合は、`Fintype.exists_ne_map_eq_of_card_lt` という形式があります。全体のタイプは鳩と穴であるため、フィンセットは必要ありません。

```lean
example (f : Fin 5 → Fin 4) : ∃ x y, x ≠ y ∧ f x = f y :=
  Fintype.exists_ne_map_eq_of_card_lt f (by simp)
```

::: check chk:sfq-finite
1. `#eval ({3, 1, 3} : Finset ℕ).card` は何を印刷しますか?またその理由は何ですか?
2. フィンセットには順序がないにもかかわらず、フィンセットの合計が明確に定義されているのはなぜですか?
3. `Finset ℕ`、`Fintype ℕ`、`Set.Finite s` のどれがデータで、どれが命題ですか?
:::
