---
title: 「統一性と無駄のない」
---

セクション 11.6 では、`Bool` からそれ自体までの 2 つの等価性を数えました。 Lean with Mathlib では、カウントは定理です。 `notEquiv` を 2 つの関数が `not` である同値とします。

::: proposition prop:idty-bool-equivs (Bool の等価性)
タイプ `Bool ≃ Bool` には、`Equiv.refl Bool` と `notEquiv` という 2 つの要素があり、それらは異なります。
:::

::: proof
2 つの等価性は、それらの関数が各点で一致する場合 (`Equiv.ext`) に等しくなります。同値 `e` は単射的であるため、`e true` と `e false` は異なり、これら 2 つの値の 4 つのケースは 2 つ残ります。 `e true = true` と `e false = false` の場合、`e` は両方の点で ID と一致します。 `e true = false` と `e false = true` の場合、`e` は `not` と一致します。 `true` で異なるため、この 2 つは異なります。 ∎
:::

::: lean prop:idty-bool-equivs
:::

Mathlib を使用した Lean 4.36.0 は次の証明をチェックします。

```lean
def notEquiv : Bool ≃ Bool := ⟨not, not, Bool.not_not, Bool.not_not⟩

theorem refl_ne_not : Equiv.refl Bool ≠ notEquiv := fun h =>
  Bool.noConfusion (congrArg (fun e : Bool ≃ Bool => e true) h)

theorem bool_equivs (e : Bool ≃ Bool) : e = Equiv.refl Bool ∨ e = notEquiv := by
  cases ht : e true <;> cases hf : e false
  · exact absurd (e.injective (ht.trans hf.symm)) Bool.noConfusion
  · exact Or.inr (Equiv.ext fun b => by cases b <;> simp [notEquiv, ht, hf])
  · exact Or.inl (Equiv.ext fun b => by cases b <;> simp [ht, hf])
  · exact absurd (e.injective (ht.trans hf.symm)) Bool.noConfusion
```

Mathlib は、`Fintype.card (Bool ≃ Bool) = 2` が `rfl` によって保持される数値も計算します。一価性の場合、2 つの同値は、$\mathrm{Bool}$ からそれ自体への 2 つのパス $\mathrm{ua}(\mathrm{id})$ および $\mathrm{ua}(\mathrm{not})$ を与えますが、$\mathrm{idtoeqv}$ がそれらを異なる同値に送信するため、それらは異なります。 @fig:idty-boolが描いてます。

::: figure fig:idty-bool {fig=f7-idty-bool width=1.0}
$\mathrm{Bool}$ の 2 つの等価性と、それらが与える 2 つのループ。左側では、$\{\mathrm{false}, \mathrm{true}\}$ の 2 つのコピー間の矢印として同一性と否定が示されています。右側は、$\mathrm{Bool}$ 付近の宇宙で、ループ $\mathrm{ua}(\mathrm{id})$ ($\mathrm{refl}$) とループ $\mathrm{ua}(\mathrm{not})$ があります。
:::

Leanでは、`Bool = Bool` は命題であるため、2 つの異なる証明を保持することはできません。Leanには `Equiv.cast : α = β → α ≃ β` があり、マップには $\mathrm{idtoeqv}$ があり、定義上、`Equiv.cast rfl` は `Equiv.refl` です。したがって、`Bool` での `Equiv.cast` の逆は、Leanと矛盾します。

::: theorem thm:idty-not-lean (一価性はリーンと矛盾します)
`ua : (Bool ≃ Bool) → Bool = Bool` がすべての `e` について `Equiv.cast (ua e) = e` を満たすようにします。続いて`False`。
:::

::: proof
無関係の証明により、`ua notEquiv` と `rfl` は `Bool = Bool` (@prop:idty-lean-uip) の同じ証明になります。したがって、`notEquiv` の仮説では、@prop:idty-bool-equivs に対して `Equiv.cast rfl = notEquiv`、つまり `Equiv.refl Bool = notEquiv` となります。Leanでは:

```lean
theorem not_univalence_bool (ua : (Bool ≃ Bool) → Bool = Bool)
    (h : ∀ e, Equiv.cast (ua e) = e) : False :=
  refl_ne_not ((proof_irrel (ua notEquiv) rfl ▸ h notEquiv : Equiv.cast rfl = notEquiv))
```

∎
:::

::: lean thm:idty-not-lean
:::

定理は、$\mathrm{idtoeqv}$ を `Bool` にする一価性の半分だけを必要とします。コマンド `#print axioms not_univalence_bool` は、第 12 章で検討するLeanの 3 つの公理である `propext`、`Classical.choice`、および `Quot.sound` をリストします。証明の議論ではそれらはどれも使用されません。重要なステップは証明の無関連性、つまりカーネルの規則です。 @fig:idty-lean は、`Eq` が位置する場所を示します。

::: figure fig:idty-lean {fig=f7-idty-lean width=1.0}
Lean の `Eq` が置かれている場所。ユニバース `Prop` は項のペアごとに `a = b` を保持し、その項は内容のない証明であるため、`Eq` は定義により UIP と公理 K を満たします。その上のユニバース `Type u` は、多くの項を持つタイプである `α ≃ β` を保持します。 Univalence は、`Prop` の `Bool = Bool` から `Type` の `Bool ≃ Bool` に結合しますが、2 つのサイズは異なります。
:::

したがって、Lean理論とホモトピー型理論はセクション 11.4 の最初の選択肢に含まれます。 Lean は、`Eq` を `Prop` に置き、UIP、商からの関数拡張性、およびより単純なカーネルを取得します。ホモトピー型理論は経路を維持し、一価性を獲得します。 Mathlib は、一価性が他の手段によって与えるものの一部に到達します。ある型に関するステートメントは、`Equiv` をデータとして使用して、同等の型に手動で移動されます。 Mathlib には、`Equiv.group` などの等価性に沿って構造を移動する関数があり、`β` および `α ≃ β` 上の群から `α` に群構造を与えます。 Univalence では、そのような移動はすべて輸送手段で行われます。

::: check chk:idty-lean
1. `ua (Equiv.refl Bool)` に関する仮説に対して、@thm:idty-not-lean の証明が失敗するのはなぜですか?
2. `Fintype.card (Bool ≃ Bool) = 2` は一価性と一致しますか?
:::
