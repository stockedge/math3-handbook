---
title: 「３つの公理」
---

Lean は、そのライブラリー `Init` で 4 つの安全な公理を宣言し、コンパイラーのみに対して 8 つの `unsafe` の公理 (`lcProof` など) を宣言します。これは、カーネルが安全な宣言で拒否します。 4 つのうち、`sorryAx` は不足している証明 (@sec:lkern-trust) を表します。他の 3 つは、F4 (@def:tac-standard-axioms) の [[標準公理|標準公理]] です。このセクションは、F4 が約束したディアコネスクの定理 (@prop:tac-em-from-choice) を証明します。選択は、他の 2 つと合わせて、除外された中央を与えます。

## 公理

これらは、Lean 4.36.0 のファイル `Init/Core.lean` および `Init/Prelude.lean` にある 3 つの宣言です。

```lean
axiom propext {a b : Prop} : (a ↔ b) → a = b
axiom Quot.sound : ∀ {α : Sort u} {r : α → α → Prop} {a b : α},
    r a b → Eq (Quot.mk r a) (Quot.mk r b)
axiom Classical.choice {α : Sort u} : Nonempty α → α
```

カーネルの場合、それぞれは `axiomDecl` (@def:lkern-environment) であり、型はありますが値はなく、何も展開されません。

公理 `propext` (@def:sfq-propext) は、2 つの等価な命題が等しいことを示します。公理 `Classical.choice` は、$A$ が要素を持つことの証明、命題 `Nonempty A` の証明を取得し、$A$ の要素を与えます。 `Nonempty A` の証明はすべて等しい (@prop:lkern-proof-irrelevance) ため、`Classical.choice` は空ではない型の要素を毎回同じように 1 つずつ選択します。

ライブラリはそこから `Classical.choose` を定義します。 $A$ の述語 $P$ と $\exists x,\ P\,x$ の証明 $h$ の場合、項 `Classical.choose h` は $A$ の要素であり、`Classical.choose_spec h` はプロパティ $P$ を持つことを証明します。

## ディアコネスクの定理

::: theorem thm:lkern-diaconescu (ディアコネスク)
Leanの型理論では、公理 `Classical.choice` および `propext` と関数拡張性を使用して、各命題 $p$ は $p \vee \neg p$ を満たします。
:::

::: proof
`Prop` で 2 つの述語を定義します。

$$
U\,x := (x = \mathrm{True}) \vee p, \qquad V\,x := (x = \mathrm{False}) \vee p 。
$$ {#eq:lkern-diaconescu-uv}

どちらも要素を持っています。$U\,\mathrm{True}$ はその左側で保持され、$V\,\mathrm{False}$ はその左側で保持されます。 $h_U$ と $h_V$ をこれら 2 つの存在証明とし、$u := \mathrm{choose}\,h_U$ と $v := \mathrm{choose}\,h_V$ とすることで、`choose_spec` によって $U\,u$ と $V\,v$ が成り立ちます。

まず、$p$ は $u = v$ を意味します。 $p$ と仮定します。次に、各 $x$ について、$U\,x$ と $V\,x$ の両方が右側で保持されるため、$U\,x \leftrightarrow V\,x$、`propext` から $U\,x = V\,x$ が得られます。機能拡張性により $U = V$ が提供されます。ここで、$U$ を $\mathrm{choose}\,h_U$ という用語で $V$ に書き換えます。これは $\mathrm{choose}\,h'$ になり、$h'$ が $\exists x,\ V\,x$ の証明になります。証拠により、$h' \equiv h_V$は無関係なので、$u = \mathrm{choose}\,h' = \mathrm{choose}\,h_V = v$になります。

次に、2 つのファクト $U\,u$ と $V\,v$ を見てください。どちらかの右辺が成立すれば、$p$が成立し、$p \vee \neg p$が続きます。それ以外の場合は、$u = \mathrm{True}$ および $v = \mathrm{False}$。次に、$u \neq v$。$\mathrm{True} = \mathrm{False}$ は、`True` の証明を `False` の証明に変えることになるからです。最初の部分までに、$p$ は $u = v$ を与えるため、$\neg p$ が成立し、再び $p \vee \neg p$ が続きます。
:::

::: lean thm:lkern-diaconescu
:::

証明では、$u$ および $v$ の `Classical.choice`、$U\,x = V\,x$ の `propext`、関数拡張性の `Quot.sound` から @thm:lkern-funext までの 3 つの公理をそれぞれ使用します。また、公理ではなくカーネルの規則である証明の無関連性も使用します。 @fig:lkern-diaconescu は 2 つのケースを描画します。選択関数では、どちらの場合に該当するかはわかりませんが、その 2 つの答えからわかります。これは **ディアコネスクの定理** と呼ばれる定理です。ディアコネスクは、選択によってトポスの論理がブールになるトポス [@diaconescu1975] についてそれを証明しました。

::: figure fig:lkern-diaconescu {fig=f7-lkern-diaconescu width=1.0}
ディアコネスクの証明の 2 つの述語。それぞれ、それが成立する命題の領域として描画され、`True` と `False` がマークされます。左側では、$p$ は false です。$U$ は `True` のみを保持し、$V$ は `False` のみを保持し、選択肢は異なる $u = \mathrm{True}$ と $v = \mathrm{False}$ を選択します。右側では、$p$ が真です。$U$ と $V$ はすべての命題を保持し、等しいため、選択肢は等しいです。
:::

つまり、Leanのロジックは古典的なものです。インスタンス `Classical.propDecidable` は、背後にアルゴリズムがなくても、各命題を `Classical.choice` によって決定できるようにするため、これを使用するコードは `noncomputable` とマークする必要があります。

## Classical.em、一行ずつ

ライブラリは、同じ引数によって、ファイル `Init/Classical.lean` 内の `Classical.em` という名前の定理を証明します。

```lean
theorem em (p : Prop) : p ∨ ¬p :=
  let U (x : Prop) : Prop := x = True ∨ p
  let V (x : Prop) : Prop := x = False ∨ p
  have exU : ∃ x, U x := ⟨True, Or.inl rfl⟩
  have exV : ∃ x, V x := ⟨False, Or.inl rfl⟩
  let u : Prop := choose exU
  let v : Prop := choose exV
  have u_def : U u := choose_spec exU
  have v_def : V v := choose_spec exV
  have not_uv_or_p : u ≠ v ∨ p :=
    match u_def, v_def with
    | Or.inr h, _ => Or.inr h
    | _, Or.inr h => Or.inr h
    | Or.inl hut, Or.inl hvf =>
      have hne : u ≠ v := by simp [hvf, hut]
      Or.inl hne
  have p_implies_uv : p → u = v :=
    fun hp =>
    have hpred : U = V :=
      funext fun x =>
        have hl : (x = True ∨ p) → (x = False ∨ p) :=
          fun _ => Or.inr hp
        have hr : (x = False ∨ p) → (x = True ∨ p) :=
          fun _ => Or.inr hp
        show (x = True ∨ p) = (x = False ∨ p) from
          propext (Iff.intro hl hr)
    have h₀ : ∀ exU exV, @choose _ U exU = @choose _ V exV := by
      rw [hpred]; intros; rfl
    show u = v from h₀ _ _
  match not_uv_or_p with
  | Or.inl hne => Or.inr (mt p_implies_uv hne)
  | Or.inr h   => Or.inl h
```

::: proposition prop:lkern-em-classical (Classical.em) {lean="none: the statement is about a proof term and the output of print axioms, which a statement in Lean cannot express"}
Lean 4.36.0 の `Classical.em` という用語は @thm:lkern-diaconescu の証明であり、`#print axioms Classical.em` は `[propext, Classical.choice, Quot.sound]` を出力します。
:::

::: proof
用語を一行ずつ読んでください。 2 つの `let` は、@eq:lkern-diaconescu-uv の $U$ と $V$ を定義します。カーネルの場合、これらは `letE` ノードであり、ζ ステップによって削除されます。 2 つの `have` は存在証明 $h_U$ と $h_V$ であり、`u`、`v`、`u_def`、`v_def` は選択肢とそのプロパティです。 `not_uv_or_p` という用語は証明の 2 番目の部分の事例分析です。`match` は `Or` の再帰関数の適用となり、戦術 `simp` は $u = \mathrm{True}$ と $v = \mathrm{False}$ から $u \neq v$ を証明します。 `p_implies_uv` という用語は最初の部分です。`hpred` は、`funext` と `propext` による $U = V$ であり、`h₀` は、$U$ を `rw` で $V$ に書き換えます。書き換え後は両側とも $\exists x,\ V\,x$ の証明の `choose` となり、証明無関係により `rfl` がゴールを閉じます。最後の `match` は 2 つの部分をまとめたもので、対偶の `mt` を使用します。定数 `choose` および `choose_spec` は、`Classical.choice`、`Quot.sound` (@thm:lkern-funext) 上の `funext` に依存し、`propext` は名前によって使用されます。この項の他の定数、特に `simp` による証明の定数は、`#print axioms` がそれぞれについて示しているように、他の公理を追加しません。したがって、リストにはこれら 3 つの公理が含まれています。
:::

::: check chk:lkern-axioms
1. @thm:lkern-diaconescu の証明でステップ $U = V$ で使用される 3 つの公理のうちどれを使用しますか?
2. なぜ 2 つの証明 $h'$ と $h_V$ に対して証明に $\mathrm{choose}\,h' = \mathrm{choose}\,h_V$ が必要なのでしょうか?また、カーネルのどのルールがそれに与えているのでしょうか?
:::
