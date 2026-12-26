---
title: 演習
---

::: exercise exr:typ-check-ten {level=1 lean=true}
Write down the type of each term. Then check your answers with `#check`.

```lean
#check 7
#check (7 : ℤ) - 10
#check (1, (2 : ℝ))
#check [true, false]
#check fun (n : ℕ) => n = 0
#check ∃ n : ℕ, n > 3
#check @Nat.succ
#check (Nat.succ, Nat.pred)
#check ℕ × Bool
#check Fin
```
:::

::: exercise exr:typ-five-funs {level=1 lean=true}
各関数を `fun` で記述し、2 つの値に対して `#eval` で確認します。 (a) The function $x \mapsto 3x + 1$ on `ℤ`. (b) `ℕ × Bool` のペアの 2 つの部分を交換する関数。 (c) `f : ℕ → ℕ` を受け取り、`f 0 + f 1` を与える関数。 (d) `f` および `g` の関数としての、`f g : ℕ → ℕ` の合成 $g \circ f$。 (e) `n`をリスト`[n, n, n]`に送信する関数。
:::

::: exercise exr:typ-tautologies {level=1 lean=true}
戦術を使わずに、各ステートメントを用語で証明します。

```lean
example (p q : Prop) : p → q → p := sorry
example (p q : Prop) : p ∧ q → p ∨ q := sorry
example (p q r : Prop) : (p → q → r) → (p → q) → p → r := sorry
example (p : Prop) : ¬(p ∧ ¬p) := sorry
example (p q : Prop) : (p ∨ q) ∧ ¬p → q := sorry
```
:::

::: exercise exr:typ-universe-of {level=1 lean=true}
Give the type of each term: `Bool`, `Bool → Prop`, `Prop → Bool`, `Type → Type`, `∀ n : ℕ, n = n`, `List Prop`, `List Type`.タイプ `Prop` はどれですか?またその理由は何ですか?
:::

::: exercise exr:typ-curry {level=2 lean=true}
`(p ∧ q → r) ↔ (p → q → r)` という項を使って証明してください。 Then explain how this equivalence matches the curried form of a function of two arguments in @sec:typ-functions.
:::

::: exercise exr:typ-de-morgan {level=2 lean=true}
Prove the three laws of de Morgan below as terms. The third one needs the excluded middle: start with `(Classical.em p).elim`.

```lean
example (p q : Prop) : ¬(p ∨ q) ↔ ¬p ∧ ¬q := sorry
example (p q : Prop) : ¬p ∨ ¬q → ¬(p ∧ q) := sorry
example (p q : Prop) : ¬(p ∧ q) → ¬p ∨ ¬q := sorry
```
:::

::: exercise exr:typ-exists {level=2 lean=true}
条件を使って証明しましょう。次に、`P` と `Q` の例を使用して、最初のステートメントの逆が偽となる理由を述べます。

```lean
example (P Q : ℕ → Prop) : (∃ x, P x ∧ Q x) → (∃ x, P x) ∧ (∃ x, Q x) := sorry
example (P : ℕ → Prop) : (¬∃ x, P x) ↔ ∀ x, ¬P x := sorry
```
:::

::: exercise exr:typ-compose {level=2 lean=true}
`compose {α β γ : Type} (g : β → γ) (f : α → β) : α → γ` を定義します。 Find the type of `@compose`, and say which arguments are implicit and why Lean can find them.
:::

::: exercise exr:typ-tree-size {level=2 lean=true}
@sec:typ-inductive のタイプ `BTree` に対して、`BTree.size`、ノード数 `node` を定義します。 Prove that `t.mirror.size = t.size` for each tree `t`, by induction on `t`.
:::

::: exercise exr:typ-append {level=2 lean=true}
For the type `MyList` of @sec:typ-inductive, define `append : MyList α → MyList α → MyList α` by recursion on the first list. `append nil l = l` と `append l nil = l` を証明してください。 2 つの証明のうちどちらが `rfl` ですか?またその理由は何ですか?
:::

::: exercise exr:typ-option {level=2 lean=true}
リストの最初の項を与える `head? : List α → Option α` を定義するか、空のリストの場合は `none` を定義します。 Then prove that `head? (a :: l) = some a`, and that `head? l = none` exactly when `l = []`.
:::

::: exercise exr:typ-rfl-or-not {level=2 lean=true}
`n : ℕ` を含む各方程式について、`rfl` がそれを証明するかどうかを述べ、Leanで確認します。 (a) `n + 1 = Nat.succ n`; (b) `1 + n = Nat.succ n`。 (c) `n * 0 = 0`。 (d) `0 * n = 0`。 (e) `n * 1 = n`; (f) `2 * 3 = 6`; (g) `[1, 2] ++ [3] = [1, 2, 3]`。 `rfl` ではないそれぞれについて、それを証明する Mathlib の補題を見つけます。
:::

::: exercise exr:typ-add-left {level=3 lean=true source=buzzard2023}
ここでは、F1 の型 `MyNat`、2 番目の引数の再帰によるその加算を含む @sec:numbers-in-lean、および最初の引数の再帰による 2 番目の加算 `add'` を示します。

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

theorem add'_eq_add (m n : MyNat) : add' m n = add m n := sorry

end MyNat
```

`add'_eq_add`を証明してください。まず、`rfl` で各関数のどの方程式が成り立つかを求めます。
:::

::: exercise exr:typ-even {level=3 lean=true}
偶数を帰納族として定義します。

```lean
inductive Ev : ℕ → Prop where
  | zero : Ev 0
  | step (n : ℕ) : Ev n → Ev (n + 2)

theorem ev_iff (n : ℕ) : Ev n ↔ n % 2 = 0 := sorry
```

`ev_iff`を証明してください。左から右への方向については、`Ev n` の証明で帰納法を使用します。他の方向の場合は、`n` に対して強い帰納法を使用するか、最初に各 `k` に対して `Ev (2 * k)` を証明します。
:::

::: exercise exr:typ-btree-rec {level=3 lean=true}
ケースの代わりにリカーサ `BTree.rec` を使用して @sec:typ-inductive の関数 `BTree.sum` を書き、2 つの定義が各ツリーで一致することを証明します。リカーサの引数を確認するには、`#check @F4.BTree.rec` を使用します。
:::

::: exercise exr:typ-ackermann {level=4 lean=true source=avigad2024tpil}
アッカーマン関数は、$A(0, n) = n + 1$、$A(m + 1, 0) = A(m, 1)$、および $A(m + 1, n + 1) = A(m, A(m + 1, n))$ によって定義されます。それをLeanで定義します。最後の呼び出しは、より小さい 2 番目の引数ではないため、Lean には対策が必要です。2 つの引数のペアを、最初の引数、次に 2 番目の引数の順序で `termination_by` に与えます。このペアの順序に各ステップで続く無限チェーンがない理由を説明し、その中で 3 つの再帰呼び出しがそれぞれ続くことを確認してください。
:::

::: exercise exr:typ-girard {level=4 source=hurkens1995}
ヒュルケンス以降の`U : U`によるタイプ理論におけるジラールのパラドックスの段階を言葉で説明してください。すべての十分な根拠のある注文を収集する役割を果たすものは何ですか? `U : U` はどこに入力されますか?集合論におけるブラリ・フォルティのパラドックスと比較してください。
:::

::: exercise exr:typ-go-checker {level=2 compute=true}
10 個の用語に対して型チェッカー `examples/F4/stlc` を実行します。そのうち 5 個は独自に選択したトートロジーを証明し、5 個は失敗します。プログラムを実行する前に、失敗ごとにメッセージを予測します。次に、`(p → q) → (p × r) → (q × r)` の用語をテストに追加します。
:::
