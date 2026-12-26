---
title: リーンにおける量指定子
---

## 戦術としての量化子ルール {#sec:fnd-lean-link link=F4}

このセクションはその章を F4 にリンクしており、本の残りの部分はそれに依存しません。 Lean では、型 `α` に関するステートメント $\forall x \, P(x)$ は、[[依存関数型|依存関数型]] `∀ x : α, P x` (@def:typ-dependent-function-type) です。証明は、要素 `x` を受け取り、`P x` の証明を返す関数です。 `∃ x, P x` の証明は、要素とその証明のペアです。第 3 章のルールがLeanセクションで行ったように、この章のルールはそのような用語を構築する方法になります。この表には、各ルールの用語 (@def:tac-term-proof) と戦術 (@def:tac-tactic-proof) が示されています。

|ルール |Lean用語 |無駄のない戦術 |
| --- | --- | --- |
| ${\forall}\mathrm{I}$ | `fun x => ...` | |
| ${\forall}\mathrm{E}$ | `h t` の `h : ∀ x, P x` | `exact h t`、`specialize h t` |
| ${\exists}\mathrm{I}$ | `⟨t, hp⟩` の `hp : P t` | `exact ⟨t, hp⟩`、`use t` (Mathlib) |
| ${\exists}\mathrm{E}$ | `Exists.elim h fun x hx => ...` | |
| ${=}\mathrm{I}$ | `rfl` | |
| ${=}\mathrm{E}$ | `h ▸ hp` の `h : t = u` | |

@fig:fnd-opening の導出と @prop:fnd-exchange の導出を次に示します。最初は用語として、2 番目は戦術証明としてです。

```lean
theorem forall_and_left' (α : Type) (P Q : α → Prop) : (∀ x, P x ∧ Q x) → ∀ x, P x :=
  fun h1 x => (h1 x).left

theorem exchange (α : Type) (R : α → α → Prop) : (∃ x, ∀ y, R x y) → ∀ y, ∃ x, R x y := by
  intro h y
  obtain ⟨x, hx⟩ := h
  exact ⟨x, hx y⟩
```

最初の項では、`fun h1` はラベル 1 の ${\to}\mathrm{I}$、`fun x` は ${\forall}\mathrm{I}$、`h1 x` は用語 $x$ の ${\forall}\mathrm{E}$、`.left` は ${\wedge}\mathrm{E}$ です。 2 番目の証明では、`intro h y` は ${\to}\mathrm{I}$ と ${\forall}\mathrm{I}$ を与え、`obtain` は ${\exists}\mathrm{E}$、`hx y` は ${\forall}\mathrm{E}$ となり、そのペアは ${\exists}\mathrm{I}$ になります。コマンド `#print axioms` は、どちらの証明も公理に依存しないことを報告します。

## なぜLeanには固有変数テストがないのか

条件は項の構築方法によって成立するため、Leanは固有変数条件を個別にテストすることなくこれらの証明をチェックします。各用語は、範囲内の変数と仮説のリストであるコンテキストで形成されます。 `fun x => b` という用語は、`b` のコンテキストに新しい変数 `x` を追加します。以前のコンテキスト内にあった仮説は、`x` が存在する前に形成されたものであるため、それについて言及することはできません。オープンな仮定では、$x$ を解放することはできません。コンテキストにすでに `x` という名前の変数がある場合、新しい変数は同じ名前の別の変数であり、Lean では古い変数が `x✝` として表示されます。

${\exists}\mathrm{E}$ の場合、`Exists.elim` のタイプは `(∃ x, p x) → (∀ a, p a → b) → b` です。ゴール `b` は証人 `a` が存在する前に固定されるため、`b` はそれについて言及できません。これは、$\psi$ で $x$ が空いていない条件です。 `obtain` は現在の目標の残りの部分でのみ証人を導入するため、証人を逃がそうとする戦術証明は失敗します。

## Leanの酒飲み

@prop:fnd-drinker のドリンカー式には、微積分に組み込まれている 2 つのものが必要です。Lean型は空である可能性があり、空型の場合は式が false になるため、ステートメントは `[Nonempty α]` を想定します。証明は古典的なもので、`Classical.not_forall` は Lean 独自のロジックの @prop:fnd-quantifier-negation のパート 1 です。

```lean
theorem drinker (α : Type) [Nonempty α] (D : α → Prop) : ∃ x, D x → ∀ y, D y := by
  by_cases h : ∀ y, D y
  · obtain ⟨a⟩ := ‹Nonempty α›
    exact ⟨a, fun _ => h⟩
  · obtain ⟨y, hy⟩ := Classical.not_forall.mp h
    exact ⟨y, fun hd => absurd hd hy⟩
```

`by_cases` の 2 つのケースは、@fig:fnd-drinker の 2 つのツリーであり、`#print axioms drinker` は `Classical.choice` をリストします。これらはLeanの命題に関する定理であり、第 3 章のLeanのセクションにあるような、この章の公式に関する定理ではありません。微積分で公式が導出可能であるというLeanの証明には、公式の帰納的定義として微積分が必要ですが、F4 ではそれが得られません。
