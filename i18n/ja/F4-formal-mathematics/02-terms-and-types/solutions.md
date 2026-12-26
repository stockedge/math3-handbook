---
title: ソリューション
---

## 小切手の答え

::: answer chk:typ-terms
1. `1 / 3 : ℚ`と`[1, 2] : List ℝ`。リストでは、最初のエントリのタイプによって 2 番目のエントリのタイプが決まります。
2. `ℕ` はセットではなく型であり、`3 : ℕ` はステートメントではなく用語に関する判断です。記号 `∈` には右側に `Set ℕ` の項が必要で、`{n : ℕ | n < 5}` はその 1 つであるため、`3 ∈ {n : ℕ | n < 5}` は `Prop` のステートメントになります。
3. `a` および `b`: ステートメントは `↑a - ↑b < 0` で、減算の前に両方の数値が `ℤ` にキャストされます。
:::

::: answer chk:typ-functions
1. `ℕ → Bool → ℕ`。
2. `f a b + c` は `((f a) b) + c` です。アプリケーションは左側にグループ化され、`+` よりも緊密にバインドされます。 `α → β → γ`は`α → (β → γ)`です。
3. `7`。この用語は、`fun x => x + 3` を `1` に 2 回適用します。
:::

::: answer chk:typ-dependent
1. `(n : ℕ) → Fin (n + 1)`。これは依存関数タイプです。`n` の値のタイプは `Fin (n + 1)` であり、`n` に依存します。
2. `(x : ℝ) → 0 ≤ x ^ 2`。
3. 最初の引数は `ℕ`、タイプ `α` です。 `@` がない場合、Leanは統合によってそれを見つけます。関数 `fun n => n + 3` と数値 `10` は、型 `α → α` と `α` を持つ必要があり、`10` は自然数です。
:::

::: answer chk:typ-universes
1. `ℕ → Prop : Type`、`Prop → Prop : Type`、`Type → Prop : Type 1`。
2. どちらも `Type 1` にあり、同じ用語です。値 `α → α` はステートメントではなく `Type` の型であるため、`Prop` のルールは適用されません。引数の範囲は `Type` であり、`Type 1` 内にあります。
3. `Type` という用語のタイプは `Type 1` です。ルール `Type : Type` は理論に矛盾を生じさせます (@prop:typ-no-type-in-type)。
:::

::: answer chk:typ-propositions
1. `fun hpq hnq hp => hnq (hpq hp)`。
2. `p ∧ q → p`。
3. 証明 `h₁ : p` に関するステートメント `P h₁` は、`proof_irrel h₁ h₂` で書き換えて、`P h₂` を与えることができます。したがって、1 つの証明に当てはまる各ステートメントは、`p` のすべての証明に当てはまります。
:::

::: answer chk:typ-inductive
1. 3 つ: `a`、`b`、`c`。異なるコンストラクターは異なる項を与え、他の項はありません。
2. コンストラクターは `none` および `some` です。用語は、`none`、`some false`、および `some true` です。
3. ケースによる定義にはコンストラクターごとに 1 つのケースが必要ですが、`False` にはケースがありません。したがって、ケースのリストは空であり、定義は完了しています。
:::

::: answer chk:typ-recursion
1. `l` および `r` では、タイプ `BTree` の引数。番号 `a` のタイプは、`BTree` ではなく、`ℕ` です。
2. モチーフは `fun _ => ℕ`、`0` の値は `1`、ステップは `fun _ r => 2 * r` です。
3. それ以外の場合は、`f n = f n + 1` などの定義が受け入れられます。次に、`f 0 = f 0 + 1` を実行すると、`False` の証明である `0 = 1` が得られます。
:::

::: answer chk:typ-defeq
1. `3 * 1 = 3`のみ。 `1 * n` では、2 番目の引数が変数 `n` であるため、計算は停止します。 `n * 1` では、1 つのステップで `n * 0 + n` が得られ、次に `0 + n` が得られ、@sec:typ-defeq と同様にそこで停止します。
2. `0 + n` の計算では、コンストラクターではない 2 番目の引数 `n` が調べられます。このステートメントは `n` の各値に当てはまりますが、証明には `n` での帰納が必要です。
3. いいえ、`decide` にはステートメントを決定するアルゴリズムが必要ですが、Lean にはすべての自然数に関するステートメント用のアルゴリズムがありません。 `Decidable` インスタンスが見つからないと報告されます。
:::

## ソリューション

::: solution exr:typ-check-ten
Leanの答えは以下の通りです。

```text
7 : ℕ
7 - 10 : ℤ
(1, 2) : ℕ × ℝ
[true, false] : List Bool
fun n => n = 0 : ℕ → Prop
∃ n, n > 3 : Prop
Nat.succ : ℕ → ℕ
(Nat.succ, Nat.pred) : (ℕ → ℕ) × (ℕ → ℕ)
ℕ × Bool : Type
Fin (n : ℕ) : Type
```

他に何も解決しない場合、数値 `7` は `ℕ` 型になります。 `Fin` は `ℕ` から型への関数であるため、`ℕ → Type` にあります。 Lean は、引数の名前を `Fin (n : ℕ) : Type` として出力します。
:::

::: solution exr:typ-five-funs
たとえば、それぞれ 1 つの値を指定すると、次のようになります。

```lean
#eval (fun (x : ℤ) => 3 * x + 1) (-2)
#eval (fun (p : ℕ × Bool) => (p.2, p.1)) (3, true)
#eval (fun (f : ℕ → ℕ) => f 0 + f 1) (fun n => n + 10)
#eval (fun (g f : ℕ → ℕ) => g ∘ f) (· + 1) (2 * ·) 5
#eval (fun (n : ℕ) => [n, n, n]) 4
```

```text
-5
(true, 3)
21
11
[4, 4, 4]
```
:::

::: hint exr:typ-tautologies
各用語を `fun` で開始し、仮説ごとに 1 つの名前を付けます。 `¬` の場合、`¬p` は `p → False` であることを思い出してください。
:::

::: solution exr:typ-tautologies
```lean
example (p q : Prop) : p → q → p := fun hp _ => hp
example (p q : Prop) : p ∧ q → p ∨ q := fun h => Or.inl h.1
example (p q r : Prop) : (p → q → r) → (p → q) → p → r :=
  fun f g hp => f hp (g hp)
example (p : Prop) : ¬(p ∧ ¬p) := fun h => h.2 h.1
example (p q : Prop) : (p ∨ q) ∧ ¬p → q :=
  fun h => h.1.elim (fun hp => (h.2 hp).elim) (fun hq => hq)
```

第 3 項は組み合わせ論理のルール S です。最後の項では、`p` が `False` を与え、`False.elim` がそれを `q` に変える場合です。
:::

::: solution exr:typ-universe-of
```lean
#check Bool
#check Bool → Prop
#check Prop → Bool
#check Type → Type
#check ∀ n : ℕ, n = n
#check List Prop
#check List Type
```

```text
Bool : Type
Bool → Prop : Type
Prop → Bool : Type
Type → Type : Type 1
∀ (n : ℕ), n = n : Prop
List Prop : Type
List Type : Type 1
```

`Prop` には `∀ n : ℕ, n = n` のみが含まれます。これは値がステートメントである依存関数タイプであるため、ステートメントです。タイプ `Bool → Prop` は、値がステートメントである関数のタイプです。 `Prop` は `Type` の項であるため、関数タイプは `Type` になります。
:::

::: solution exr:typ-curry
```lean
example (p q r : Prop) : (p ∧ q → r) ↔ (p → q → r) :=
  ⟨fun h hp hq => h ⟨hp, hq⟩, fun h hpq => h hpq.1 hpq.2⟩
```

ペアの関数 `α × β → γ` は、2 つの部分を一度に 1 つずつ取得する関数 `α → β → γ` と一致します。同等なのは、タイプ `p ∧ q` と `p → q → r` の一致です。最初の方向はカリーで、2 番目の方向はアンカリーです。
:::

::: hint exr:typ-de-morgan
第 3 法則では、`p` が成り立つ場合、`q` は失敗するはずなので、`¬q` を証明します。
:::

::: solution exr:typ-de-morgan
```lean
example (p q : Prop) : ¬(p ∨ q) ↔ ¬p ∧ ¬q :=
  ⟨fun h => ⟨fun hp => h (Or.inl hp), fun hq => h (Or.inr hq)⟩,
   fun h hpq => hpq.elim h.1 h.2⟩
example (p q : Prop) : ¬p ∨ ¬q → ¬(p ∧ q) :=
  fun h hpq => h.elim (fun hnp => hnp hpq.1) (fun hnq => hnq hpq.2)
example (p q : Prop) : ¬(p ∧ q) → ¬p ∨ ¬q :=
  fun h => (Classical.em p).elim
    (fun hp => Or.inr (fun hq => h ⟨hp, hq⟩))
    (fun hnp => Or.inl hnp)
```

最初の 2 つの法則には公理は必要ありません。 3 番目では、用語は `¬p` と `¬q` のどちらかを選択する必要があり、除外された中間値のみがどちらであるかを示します。
:::

::: solution exr:typ-exists
```lean
example (P Q : ℕ → Prop) : (∃ x, P x ∧ Q x) → (∃ x, P x) ∧ (∃ x, Q x) :=
  fun ⟨x, hp, hq⟩ => ⟨⟨x, hp⟩, ⟨x, hq⟩⟩
example (P : ℕ → Prop) : (¬∃ x, P x) ↔ ∀ x, ¬P x :=
  ⟨fun h x hx => h ⟨x, hx⟩, fun h ⟨x, hx⟩ => h x hx⟩
```

最初のステートメントの逆は、`P x := x = 0` および `Q x := x = 1` では失敗します。それぞれに証人がいますが、`0` と `1` の両方の番号はありません。
:::

::: solution exr:typ-compose
```lean
def compose {α β γ : Type} (g : β → γ) (f : α → β) : α → γ :=
  fun x => g (f x)
#check @compose
#eval compose (· + 1) (2 * ·) 5
```

```text
@compose : {α β γ : Type} → (β → γ) → (α → β) → α → γ
11
```

3 つのタイプは暗黙的です。 Lean は、`g` と `f` のタイプからそれらを見つけます。`f : α → β` は `α` と `β` を修正し、`g : β → γ` は `γ` を修正します。
:::

::: hint exr:typ-tree-size
`node l a r` の場合、2 つの帰納仮説は `l` と `r` に関するものです。定義と仮説を使用して `simp only` を実行すると、目標は和の方程式になります。
:::

::: solution exr:typ-tree-size
```lean
namespace F4

inductive BTree where
  | leaf : BTree
  | node (l : BTree) (a : ℕ) (r : BTree) : BTree

def BTree.mirror : BTree → BTree
  | leaf => leaf
  | node l a r => node r.mirror a l.mirror

def BTree.size : BTree → ℕ
  | leaf => 0
  | node l _ r => l.size + 1 + r.size

theorem BTree.size_mirror (t : BTree) : t.mirror.size = t.size := by
  induction t with
  | leaf => rfl
  | node l a r ihl ihr =>
    simp only [BTree.mirror, BTree.size, ihl, ihr]
    omega

end F4
```

計算により `leaf` の場合が成り立ちます。 `node`の場合、目標は`r.size + 1 + l.size = l.size + 1 + r.size`となり、`omega`がそれを証明します。
:::

::: solution exr:typ-append
```lean
namespace F4

inductive MyList (α : Type) where
  | nil : MyList α
  | cons (a : α) (l : MyList α) : MyList α

def MyList.append {α : Type} : MyList α → MyList α → MyList α
  | nil, l => l
  | cons a k, l => cons a (append k l)

theorem MyList.nil_append {α : Type} (l : MyList α) :
    append nil l = l := rfl

theorem MyList.append_nil {α : Type} (l : MyList α) :
    append l nil = l := by
  induction l with
  | nil => rfl
  | cons a k ih => rw [MyList.append, ih]

end F4
```

`append nil l = l` は定義の最初のケースであるため、`rfl` がそれを証明します。 `append l nil` では、再帰は変数 `l` で行われるため、計算は停止し、`0 + n = n` が @sec:typ-defeq で行ったように、証明には `l` で帰納法が必要になります。
:::

::: solution exr:typ-option
```lean
def F4.head? {α : Type} : List α → Option α
  | [] => none
  | a :: _ => some a

example {α : Type} (a : α) (l : List α) : F4.head? (a :: l) = some a := rfl

example {α : Type} (l : List α) : F4.head? l = none ↔ l = [] := by
  cases l with
  | nil => simp [F4.head?]
  | cons a k => simp [F4.head?]
```

最初の事実は定義のケースです。 2 つ目では、`List` の 2 つのコンストラクターに分割します。 `[]` の場合は両方とも真です。 `a :: k` の場合、`some a ≠ none` と `a :: k ≠ []` であるため、両方とも false になります。
:::

::: solution exr:typ-rfl-or-not
`rfl` は (a)、(c)、(f)、(g) を証明します。他のそれぞれには、定義が参照する変数 `n` (2 番目の引数) があり、補題が必要です。

```lean
example (n : ℕ) : n + 1 = Nat.succ n := rfl
example (n : ℕ) : 1 + n = Nat.succ n := Nat.one_add n
example (n : ℕ) : n * 0 = 0 := rfl
example (n : ℕ) : 0 * n = 0 := Nat.zero_mul n
example (n : ℕ) : n * 1 = n := Nat.mul_one n
example : 2 * 3 = 6 := rfl
example : [1, 2] ++ [3] = [1, 2, 3] := rfl
```

(e) では、1 ステップの計算で `n * 0 + n` が得られ、次に `0 + n` が得られ、そこで停止します。したがって、`Nat.mul_one` は最終的に補題 `Nat.zero_add` になります。
:::

::: hint exr:typ-add-left
まず、`n` の帰納法により、`add zero n = n` と `add (succ m) n = succ (add m n)` を証明します。次に、`m` で帰納法によって主要なステートメントを証明します。
:::

::: solution exr:typ-add-left
`rfl` 別: `add m zero = m`、`add m (succ n) = succ (add m n)`、`add' zero n = n`、`add' (succ m) n = succ (add' m n)`。ヒントの 2 つの補題は、`add` の最初の引数で `zero` と `succ` を移動します。

```lean
inductive MyNat where
  | zero : MyNat
  | succ (n : MyNat) : MyNat

namespace MyNat

def add : MyNat → MyNat → MyNat
  | m, zero => m
  | m, succ n => succ (add m n)

def add' : MyNat → MyNat → MyNat
  | zero, n => n
  | succ m, n => succ (add' m n)

theorem add_succ (m n : MyNat) : add m (succ n) = succ (add m n) := rfl
theorem add'_zero (n : MyNat) : add' zero n = n := rfl
theorem add'_succ (m n : MyNat) : add' (succ m) n = succ (add' m n) := rfl

theorem zero_add (n : MyNat) : add zero n = n := by
  induction n with
  | zero => rfl
  | succ k ih => rw [add_succ, ih]

theorem succ_add (m n : MyNat) : add (succ m) n = succ (add m n) := by
  induction n with
  | zero => rfl
  | succ k ih => rw [add_succ, ih, add_succ]

theorem add'_eq_add (m n : MyNat) : add' m n = add m n := by
  induction m with
  | zero => rw [add'_zero, zero_add]
  | succ k ih => rw [add'_succ, ih, succ_add]

end MyNat
```
:::

::: hint exr:typ-even
左から右へ、`step` が `n % 2 = 0` を与え、`(n + 2) % 2 = 0` を求めるケースです。これは、`omega` が証明します。右から左に、`n = 2 * k` と書き、`k` で誘導を使用します。
:::

::: solution exr:typ-even
```lean
inductive Ev : ℕ → Prop where
  | zero : Ev 0
  | step (n : ℕ) : Ev n → Ev (n + 2)

theorem ev_iff (n : ℕ) : Ev n ↔ n % 2 = 0 := by
  constructor
  · intro h
    induction h with
    | zero => rfl
    | step k _ ih => omega
  · intro h
    obtain ⟨k, rfl⟩ : ∃ k, n = 2 * k := ⟨n / 2, by omega⟩
    clear h
    induction k with
    | zero => exact Ev.zero
    | succ j ih =>
      have e : 2 * (j + 1) = 2 * j + 2 := by ring
      rw [e]
      exact Ev.step _ ih
```

最初の方向は証明 `h` に対する帰納で、これは帰納族の項です。その場合は `Ev` の 2 つのコンストラクターです。
:::

::: solution exr:typ-btree-rec
リカーサーは、動機、`leaf` の値、`node l a r` の関数、`l`、`a`、`r`、および `l` と `r` の 2 つの値を受け取ります。

```lean
namespace F4

def BTree.sum : BTree → ℕ
  | leaf => 0
  | node l a r => l.sum + a + r.sum

#check @BTree.rec

noncomputable def BTree.sum' (t : BTree) : ℕ :=
  BTree.rec (motive := fun _ => ℕ) 0 (fun _ a _ sl sr => sl + a + sr) t

theorem BTree.sum'_eq (t : BTree) : t.sum' = t.sum := by
  induction t with
  | leaf => rfl
  | node l a r ihl ihr =>
    show l.sum' + a + r.sum' = l.sum + a + r.sum
    rw [ihl, ihr]

end F4
```

```text
@BTree.rec : {motive : BTree → Sort u_1} →
  motive BTree.leaf →
    ((l : BTree) → (a : ℕ) → (r : BTree) → motive l → motive r → motive (l.node a r)) → (t : BTree) → motive t
```

Lean のコード ジェネレーターはリカーサー `BTree.rec` をサポートしていないため、単語 `noncomputable` が必要です。カーネルは引き続きそれを使用して計算を行います。これが `show` で使用されるものです。
:::

::: hint exr:typ-ackermann
`termination_by m n => (m, n)`と書きます。 Lean は、最初の部分でペアを順序付けし、次に 2 番目の部分でペアを順序付けします。
:::

::: solution exr:typ-ackermann
```lean
def F4.ack : ℕ → ℕ → ℕ
  | 0, n => n + 1
  | m + 1, 0 => F4.ack m 1
  | m + 1, n + 1 => F4.ack m (F4.ack (m + 1) n)
termination_by m n => (m, n)

#eval F4.ack 2 3
```

```text
9
```

`F4.ack m 1` および `F4.ack m (...)` の呼び出しは、2 番目の部分が何であれ、最初の部分で `m + 1` から `m` に進みます。 `F4.ack (m + 1) n` 呼び出しは最初の部分を保持し、2 番目の部分でダウンします。この順序では、各ステップでダウンするチェーンは、最初の部分がダウンする前に 2 番目の部分でダウンすることができるのは有限の頻度に限られます。最初の部分がダウンする頻度は限られています。したがって、各チェーンは有限であり、再帰は停止します。 Lean は、測定値を取得すると、3 つの減少を自動的に証明します。値は急速に増加します。$A(4, 2) = 2^{65536} - 3$ には 19 729 桁があります。
:::

::: solution exr:typ-girard
ヒュルケンス[@hurkens1995]の主張もジラールに続く。 `U : U` では、すべての「注文」のタイプ (十分な根拠のある関係を持つ `U` のタイプ) 自体が `U` の用語です。したがって、順序付けすることもできます。ある順序が他の順序の適切な最初の部分と同形である場合、ある順序を別の順序の下に置きます。この関係には十分な根拠があるため、すべての注文をまとめたものは、注文の 1 つとなります。次に、それはそれ自体の下にありますが、十分に根拠のある関係ではこれは許可されません。各ステップは項であり、最後のステップは `False` の項です。

ルール `U : U` は、`U` を超えるすべての注文のタイプが `U` に戻される時点で入ります。集合論では、ブラリ・フォルティのパラドックスは同じ形式をとります。つまり、順順序数は適切に順序付けられているため、すべての順順序数の集合は、各順順序数よりも大きな順順序数になり、それ自体がそれらの順順序数の中に含まれます。ツェルメロの集合理論は、順序数が集合を形成しないため、それを回避します。 Lean は、すべてのオーダーのタイプを `U` から 1 レベル上に置くユニバースのスタックによってそれを回避します。
:::

::: solution exr:typ-go-checker
`examples/F4/stlc` のチェッカーは、`Var`、`Fun`、`App`、`Pair`、`Fst`、`Snd`、`Inl`、`Inr`、および `Case` で構築された用語を受け取ります。失敗の場合、@alg:typ-type-check の 3 つのルールにより、未知の変数、関数ではない項の適用、および間違った型の引数というメッセージが表示されます。最後の部分の用語は、ペアの最初の部分に `f` を適用し、2 番目の部分を保持します。

```go file=examples/F4/stlc/stlc_test.go region=pair-map
term := Fun("f", Arrow(p, q), Fun("h", Prod(p, r),
    Pair(App(Var("f"), Fst(Var("h"))), Snd(Var("h")))))
want := Arrow(Arrow(p, q), Arrow(Prod(p, r), Prod(q, r)))
```

テスト `TestPairMap` は、`term` のタイプが `want` であることを確認します。
:::
