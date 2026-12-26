---
title: リーンにおける自然控除
---

## Lean用語としてのルール {#sec:pnd-lean-link link=F4}

このセクションはその章を F4 にリンクしており、本の残りの部分はそれに依存しません。Leanでは、命題はタイプであり、その証明はそのタイプの項です ([[propositions-as-types]]、@def:typ-propositions-as-types)。自然演繹の各ルールは項を構築する方法となり、導出は項の証明 (@def:tac-term-proof) になります。この表には、仮説 `hp : p`、`hq : q` などの @fig:pnd-rule-chart のルールとLean形式が示されています。

|ルール |Lean用語 |
| --- | --- |
| ${\wedge}\mathrm{I}$ | `And.intro hp hq` |
| ${\wedge}\mathrm{E}$ | `h.left`、`h.right`、`h : p ∧ q`用 |
| ${\to}\mathrm{I}$ | `fun hp => ...`、仮定の関数 |
| ${\to}\mathrm{E}$ | `h : p → q` の `h hp`、適用される関数 |
| ${\vee}\mathrm{I}$ | `Or.inl hp`、`Or.inr hq` |
| ${\vee}\mathrm{E}$ | `f : p → r`、`g : q → r`用の`Or.elim h f g` |
| ${\bot}\mathrm{E}$ | `h : False` の場合は `False.elim h`、または `absurd hp hnp` |
| RAA | `h : ¬p → False`用の`Classical.byContradiction h` |

ルール ${\to}\mathrm{I}$ は関数です。`fun hp => t` は、`p` の証明 `hp` を受け取り、`q` の証明 `t` を返します。名前 `hp` はラベルの役割を果たし、その仮定は `fun` が終わるところで解消されます。Leanでは、`¬p` は @sec:pnd-or-negation と同様、`p → False` になります。ルール ${\vee}\mathrm{E}$ は 2 つのケースを 2 つの関数として受け取り、それぞれが独自の仮定を実行します。

用語としての @fig:pnd-opening の派生は次のとおりです。名前 `h3`、`h2`、および `h1` は、図のラベルと一致します。

```lean
theorem contra (p q : Prop) : (p → q) → (¬q → ¬p) :=
  fun h3 h2 h1 => h2 (h3 h1)
```

用語を内側から読んでください。 `h3 h1` は $p \to q$ と $p$ の ${\to}\mathrm{E}$ なので、$q$ の証明です。 `h2 (h3 h1)` は $\neg q$ と $q$ の ${\to}\mathrm{E}$ なので、`False` の証明です。 `fun` の 3 つは、${\to}\mathrm{I}$ の 3 つのステップです。コマンド `#print axioms contra` は、証明が公理に依存しないことを報告します。つまり、証明は直観的です。

F1 (@def:tactic) の戦術は、同じ用語を段階的に構築します。戦術 `intro` は ${\to}\mathrm{I}$ を下から上に読んだもので、`exact` は用語の残りの部分を示します。

```lean
example (p q : Prop) : (p → q) → (¬q → ¬p) := by
  intro h3 h2 h1
  exact h2 (h3 h1)
```

@fig:pnd-raa の右側のツリーは公理のない項であり、パースの法則には `Classical.byContradiction` が必要ですが、これは公理 `Classical.choice` に依存します。

```lean
example (p : Prop) : ¬¬(p ∨ ¬p) :=
  fun h1 => h1 (Or.inr fun h2 => h1 (Or.inl h2))

example (p q : Prop) : ((p → q) → p) → p :=
  fun h1 => Classical.byContradiction fun h2 => h2 (h1 fun h3 => absurd h3 h2)
```

第 2 項では、@prop:pnd-peirce の証明と同様に、`h2 : ¬p` は RAA が放電するという仮定であり、`fun h3 => absurd h3 h2` はそこから ${\bot}\mathrm{E}$ によって $p \to q$ を導出したものです。この導出と項の一致は、W.A. Howard [@howard1980] の型としての命題の対応です。この項は定理 (@def:tac-proof-term) の証明項であり、Leanのチェッカーは @alg:pnd-check の役割を果たします。
