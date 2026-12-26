---
title: 拡張性
---

F1 では、各点で同じ値を持つ 2 つの関数は等しく (@prop:fun-equal-functions)、お互いを暗示する 2 つのステートメントは等価です。型理論では、どちらの事実も自由にはなりません。2 つの項は、同じ項に帰着すると計算によって等しくなります。また、同じ値を持つ 2 つの関数は異なる項になる可能性があります。このセクションでは、ギャップを埋める 2 つの原則と、Leanにそれらの原則がある理由を示します。

## 機能の拡張性

`fun x : ℕ => 0 + x` と `fun x => x` という用語は、各番号で同じ値を持ちます。計算ではそれらは等しくありません。 @sec:typ-defeq が示したように、`ℕ` の加算は 2 番目の引数で再帰されるため、`x` が変数の場合、`0 + x` は削減されません。

```text
example : (fun x : ℕ => 0 + x) = (fun x => x) := rfl
```

```text
error: Type mismatch
  rfl
has type
  ?m.11 = ?m.11
but is expected to have type
  (fun x => 0 + x) = fun x => x
```

::: definition def:sfq-funext (Function extensionality) {lean="none: the theorem funext of Lean core, printed below"}
**関数拡張性** は、2 つの関数 `f g : (x : α) → β x` が、各 `x : α` に対して `f x = g x` のときに等しいという原則です。
:::

Leanでは、それは定理 `funext` であり、戦術 `funext x` はそれを適用します。

```lean
example : (fun x : ℕ => 0 + x) = (fun x => x) := by
  funext x
  simp
```

`funext x` の後の目標は 1 つの `x` に対する `0 + x = x` であり、`simp` は補題 `zero_add` でそれを証明します。 @fig:sfq-funext は 2 つの項とその値を示します。

::: figure fig:sfq-funext {fig=f4-sfq-funext width=1.0}
2 つの項と 1 つの関数。 `fun x => 0 + x` と `fun x => x` という用語は異なり、`rfl` はそれらが等しいことを証明しません。それらの値の表は各数値で一致しており、`funext` は項が等しいと結論付けます。
:::

多くの型理論では、関数の拡張性が公理となっています。 Lean ではこれは定理であり、証明にはセクション 8.6 の商の型が使用されます。

```lean
#print funext
```

```text
theorem funext.{u, v} : ∀ {α : Sort u} {β : α → Sort v} {f g : (x : α) → β x}, (∀ (x : α), f x = g x) → f = g :=
fun {α} {β} {f g} h =>
  let eqv := fun f g => ∀ (x : α), f x = g x;
  let extfunApp := fun f x => f.liftOn (fun f => f x) fun x_1 x_2 h => h x;
  congrArg extfunApp (Quot.sound h)
```

::: proposition prop:sfq-funext-from-quot (商からの関数拡張性)
`Quot.sound` と `Quot.lift` の計算規則は、関数の拡張性を証明します。
:::

::: proof
`f` と `g` が各点で一致するようにします。関数の種類に関する「各点で一致する」関係を `r` とし、商 `Quot r` を形成します。 `app : Quot r → (x : α) → β x` を `app q x = Quot.lift (fun h => h x) _ q` で定義します。関連する関数が `x` で同じ値を持つため、リフトは許可されます。計算規則により、`app (Quot.mk r f) = fun x => f x`、Leanはこの項と `f` を計算により等しいものとして扱います (規則 η)。同様に、`app (Quot.mk r g)`は`g`となります。ここで、`Quot.sound` は `Quot.mk r f = Quot.mk r g` になります。`f` と `g` は関連しているため、両側の `app` は `f = g` になります。 ∎
:::

証明では `Quot.sound` を使用し、他の公理は使用しません。したがって、8.6 節の `F4.lift_unique` と同様に、`funext` を使用する定理の `#print axioms` には、`Quot.sound` がリストされます。 @exr:sfq-funext は Lean で証明を求めます。

## 命題の拡張性

2 番目の原則は命題に関するものです。

::: definition def:sfq-propext (Propositional extensionality) {lean="none: the axiom propext of Lean core, checked by #check in Section 3.7"}
**命題拡張性** は、2 つの命題 `a b : Prop` と `a ↔ b` が等しい、つまり `a = b` であるという原則です。
:::

Leanでは、それは公理 `propext` であり、セクション 3.7 の 3 つの公理のうちの最初の公理です。これを使用すると、どのようなコンテキストでも等価性によって 1 つのステートメントを別のステートメントに置き換えることができます。

```lean
theorem F4.and_true' (p : Prop) : (p ∧ True) = p :=
  propext ⟨fun h => h.1, fun h => ⟨h, trivial⟩⟩
```

戦術 `rw` は、等価で書き換えるときに `propext` を使用します。以下の例では、`not_lt` はステートメント `¬ a < b ↔ b ≤ a` です。

```lean
theorem F4.rw_iff (a b : ℕ) (h : b ≤ a) : ¬ a < b := by
  rw [not_lt]
  exact h

#print axioms F4.rw_iff
```

```text
'F4.rw_iff' depends on axioms: [propext]
```

セクション 8.1 の `Set.ext` の証明では両方の原則が使用されました。同じメンバーを持つ 2 つのセットには、`x` から `↔` までの各 `x` で一致する述語があります。 `propext` は各 `↔` を `=` に変換し、`funext` は各点の方程式を述語の方程式に変換します。 `Set` は 1 つのフィールドを持つ構造体であるため、2 つのセットは等しいです。 `#print axioms Set.ext` が挙げた公理はこの 2 つです。

## なぜ原則が無料ではないのか

公理のない第 2 章の型理論では、関数の拡張性は証明できません。 Martin-Löf [@martinlof1984] の内包型理論にも同じことが当てはまります。同じ値を持つ 2 つの関数が等しくないという理論のモデルがあります。したがって、各証明アシスタントは選択する必要があります。 Lean は、`Quot.sound` を持つ商タイプをカーネルに追加し、関数の拡張性が続きます。他のシステムでは、関数の拡張性を公理として追加したり、他の理由でそれが定理となる理論を採用したりします。

その代償は計算の損失です。 `Quot.sound` または `propext` を使用する方程式の証明は `rfl` に還元されないため、まれに `decide` および `#reduce` がそのような証明で停止することがあります。数学の場合、この代償は小さく、Mathlib はどこでも両方の原則を使用します。たとえば、`Equiv.ext` は、マップ上の `funext` によって、2 つの等価性がそれらの値から等しいことを証明し、証明の無関連性を証明します。

::: check chk:sfq-extensionality
1. `rfl` は `(fun x : ℕ => x + 0) = (fun x => x)` を証明するのに、`(fun x : ℕ => 0 + x) = (fun x => x)` を証明しないのはなぜですか?
2. 証明に `funext` が使用され、他の公理が使用されない定理に対して、`#print axioms` はどの公理をリストしますか?
3. `Set.ext` の証明は `propext` をどのように使用しますか?
:::
