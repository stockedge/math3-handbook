---
title: カーネルがチェックする内容
---

Leanは大規模なプログラムであり、その戦術もより大規模です。 `simp`、`linarith`、`omega` は多くの人によって書かれた長いプログラムであり、その規模のプログラムにはバグが含まれています。では、なぜ戦術が見つけた証拠を信頼するのでしょうか?答えは、Leanもその戦術を信用していないということだ。このセクションでは、信頼がどこへ行くのか、つまり各証明項をチェックするカーネルと 3 つの公理への行き先を示します。

## 情報源から用語まで

証明の文章は、定理になるまでにいくつかの段階を経ます。 @fig:tac-pipeline がそれらを示します。

::: figure fig:tac-pipeline {fig=f4-tac-pipeline width=1.0}
ソーステキストから定理までのパス。パーサーはテキストを構文に変換し、エラボレーターは構文を用語に変換します。暗黙の引数を埋め、インスタンスを見つけて戦術を実行します。カーネルは項の型をチェックし、それから初めて定理が環境に導入されます。カーネルのみが信頼されます。
:::

::: definition def:tac-elaboration (Elaboration) {lean="none: a stage of the Lean system, not a declaration"}
**精緻化**は、宣言の構文を型理論の用語に変えるLeanの段階です。統合によって暗黙の引数を埋め、型クラスのインスタンスを見つけ、強制法を挿入し、表記法を展開し、戦術を実行します。定理の出力は、メタ変数を持たない証明項です。
:::

ほとんどの作業はエラボレータが行い、Leanの大部分はエラボレータです。この章のすべての戦術はその中で実行されます。戦術にバグがある場合、その出力は間違った用語、またはステートメントではないタイプの用語になります。エラボレータは出力がカーネルに送られるため、これに気づく必要はありません。

::: definition def:tac-proof-kernel (Kernel) {lean="none: a part of the Lean system, not a declaration"}
Lean の **カーネル** は、環境に入る前に各宣言をチェックするプログラムです。定理の場合、第 2 章の型理論の規則に従って証明項の型を計算し、この型がステートメントであることを定義上の等価性までチェックします。それは、項の形式、帰納型とその再帰子、商、および環境内の宣言の規則を知っています。戦術、記法、タイプクラスを知りません。
:::

カーネルは C++ で書かれた Lean の小さな部分であり、頻繁には変更されません。そのルールは、@alg:typ-type-check のルールに依存型、ユニバース、帰納型、定義展開が追加されたものです。 `lean4checker` と呼ばれるツールは、コンパイルされたファイルからカーネルを介してプロジェクトの宣言を再度実行します。また、他の人が同じ用語に対して独立したチェッカーを作成しています。戦術が構築した間違った用語はチェックに失敗し、Leanは宣言時にエラーを報告します。

::: remark rem:tac-de-bruijn (デ・ブルーイン基準)
証明アシスタントが受け入れる各証明が、システムの残りの部分から独立した小さなプログラムによってチェックできる場合、証明アシスタントは **de Bruijn 基準**を満たします。 Barendregt と Wiedijk は、1960 年代後半の Automath がすでにこの方法で動作していた de Bruijn にちなんでこの基準を [@barendregt2005; @debruijn1970] と名付けました。 Lean は、カーネルを小さなプログラムとして使用して、これを満たします。その場合、ユーザーは、精緻化者、戦術、自動化ではなく、カーネルと公理を信頼する必要があります。証明を危険にさらすことなく、新しい戦術を Lean に追加できます。
:::

## 信頼する必要のない小さなエンジン

第 2 章の小さな言語の戦術エンジンは、機能する基準を示しています。プログラム `examples/F4/goals` は、仮説、ターゲット、番号付きホールを含む目標のリストを保持します。その戦術は、セクション 3.1 にあるように、用語の断片で穴を埋めるものであり、@alg:typ-type-check の型チェッカーはそのカーネルです。

::: algorithm alg:tac-goal-engine (戦術エンジン)
1. 空のコンテキスト、ターゲットとしてのステートメント $B$、およびホール $0$ という 1 つの目標から始めます。この用語は穴 $0$ です
2. 各戦術について、最初のゴール $\Gamma \vdash A$ とホール $n$ に基づいて行動します。
3. | `intro x`: $A$ が $A_1 \to A_2$ の場合、新しいホール $m$ として $n$ を `fun (x : A₁) => ?m` で埋め、ゴールを $\Gamma, x : A_1 \vdash A_2$ とホール $m$ で置き換えます。
4. | `apply f`: $\Gamma$ の $f : A_1 \to \dots \to A_k \to A$ の場合、$n$ を $f\,?m_1 \dots ?m_k$ で埋め、目標を $k$ の目標 $\Gamma \vdash A_i$ に置き換えます。
5. | `exact t`: $t$ の $\Gamma$ のタイプが $A$ の場合、$n$ を $t$ で満たし、ゴールを削除します
6. ゴールがなくなったら、$0$ の穴から始めてピースを穴に置き、項を返します。
7. 型チェッカーで用語をチェックし、その型を $B$ と比較します。
:::

ゴールの形を変える2つの戦術はそれぞれ数行。 `Intro` は、矢印の左側をコンテキスト内に移動します。 `Apply` は、残りがターゲットになるまで `f` の型から矢印を剥がし、引数ごとにゴールを作成します。

```go file=examples/F4/goals/goals.go region=intro-apply
// Intro turns a goal A -> B into the goal B with x : A in the context.
// The hole gets fun (x : A) => ?new.
func (s *State) Intro(x string) error {
    g, err := s.first()
    if err != nil {
        return err
    }
    if g.Target.Kind != "->" {
        return fmt.Errorf("intro: the target %s is not an implication", g.Target)
    }
    hyps := append(append([]Hyp{}, g.Hyps...), Hyp{x, g.Target.Left})
    ng, h := s.newGoal(hyps, g.Target.Right)
    s.fill[g.Hole] = stlc.Fun(x, g.Target.Left, h)
    s.Goals = append([]Goal{ng}, s.Goals[1:]...)
    return nil
}

// Apply uses a hypothesis f : A1 -> ... -> An -> B on a goal B. The hole
// gets f ?1 ... ?n, and the goals A1, ..., An take the place of the goal.
func (s *State) Apply(f string) error {
    g, err := s.first()
    if err != nil {
        return err
    }
    t, ok := g.lookup(f)
    if !ok {
        return fmt.Errorf("apply: unknown hypothesis %s", f)
    }
    term := stlc.Var(f)
    var goals []Goal
    for !stlc.Equal(t, g.Target) {
        if t.Kind != "->" {
            return fmt.Errorf("apply: %s does not end in %s", f, g.Target)
        }
        ng, h := s.newGoal(g.Hyps, t.Left)
        goals = append(goals, ng)
        term = stlc.App(term, h)
        t = t.Right
    }
    s.fill[g.Hole] = term
    s.Goals = append(goals, s.Goals[1:]...)
    return nil
}
```

こちらが@fig:tac-openingの証明、エンジンをかけた状態です。 3 つの導入後の状態、次に用語、そしてチェックの結果が出力されます。

```go file=examples/F4/goals/goals_test.go region=run
target := stlc.Arrow(stlc.Arrow(p, q), stlc.Arrow(stlc.Arrow(q, r), stlc.Arrow(p, r)))
s := Start(target)
s.Intro("hpq")
s.Intro("hqr")
s.Intro("hp")
fmt.Println(s)
s.Apply("hqr")
s.Apply("hpq")
s.Exact(stlc.Var("hp"))
term, _ := s.Term()
fmt.Println(Show(term))
a, err := stlc.Check(stlc.Context{}, term)
fmt.Println(a, err, stlc.Equal(a, target))
```

```text
hpq : (p -> q)
hqr : (q -> r)
hp : p
⊢ r
fun hpq => fun hqr => fun hp => hqr (hpq hp)
((p -> q) -> ((q -> r) -> (p -> r))) <nil> true
```

状態はインフォビューに似ており、用語はLeanの用語です。このエンジンには、仮説を立てて目標を達成し、何もチェックしない `Trust` という戦術もあります。意図的なバグです。目標 `r` と仮説 `hq : q` で使用すると、適切に型指定された用語が得られますが、その型はステートメントではありません。

```go file=examples/F4/goals/goals_test.go region=trust
target := stlc.Arrow(p, stlc.Arrow(q, r))
s := Start(target)
s.Intro("hp")
s.Intro("hq")
s.Trust("hq") // closes the goal r with hq : q, a bug
term, _ := s.Term()
a, err := stlc.Check(stlc.Context{}, term)
accepted := err == nil && stlc.Equal(a, target)
```

この用語は `fun hp => fun hq => hq`、タイプ $p \to q \to q$ です。チェックではこのタイプが検出され、$p \to q \to r$ と比較され、証明が拒否されます。チェックの両方の部分が重要です。用語が適切に型付けされているかどうかのみを尋ねるカーネルは、バグによって間違ったステートメントが証明されたため、この用語を受け入れます。

## 3つの公理

カーネルは用語をルールと環境に照らしてチェックします。環境には、カーネルがチェックする定義と、カーネルが信頼する公理が保持されます。 Mathlib は 3 つの公理を使用し、Lean はそれらをコア ライブラリで宣言します。

```lean
#check @propext
#check @Quot.sound
#check @Classical.choice
```

```text
@propext : ∀ {a b : Prop}, (a ↔ b) → a = b
@Quot.sound : ∀ {α : Sort u_1} {r : α → α → Prop} {a b : α}, r a b → Quot.mk r a = Quot.mk r b
@Classical.choice : {α : Sort u_1} → Nonempty α → α
```

::: definition def:tac-standard-axioms (The standard axioms) {lean="none: three declarations of Lean core, checked by #check above"}
Lean の **標準公理** は、Mathlib が使用する 3 つの公理です。 `propext` は、2 つの同等のステートメントが等しいと述べています。 `Quot.sound` は、$r$ によって関連付けられた 2 つの項が、$r$ による商において等しいクラスを持つことを示します。 `Classical.choice` は、型が空ではないという証明を取得し、その型の項を与えます。
:::

最初の 2 つは、型を集合として読み取る場合に当てはまり、集合論のように等価性を動作させます。 @sec:tac-rewrite が使用した関数拡張性は、`Quot.sound` から証明された定理です。 3 番目は、強い形式の選択公理です。これは、他の情報を持たずに、空ではない各型の要素を選択します。これは、Leanにおけるすべての古典的ロジックのソースです。

::: proposition prop:tac-em-from-choice (Diaconescu) {lean="none: Lean core proves it as Classical.em; the proof is in F7"}
`Classical.choice`、`propext`、および関数拡張性から、各ステートメントの $p$、$p \vee \neg p$ の除外された中間が続きます。
:::

この証明では、選択を使用して、$p$ に依存する 2 つのステートメントのセットのそれぞれから要素を選択し、選択した 2 つを比較します。 F7 はそれを完全に示し、@exr:tac-diaconescu はLeanでそれに従います。Leanは `Classical.em` をこのように証明するので、排中はLeanの公理ではなく、3 つの公理の定理です。

## #print 公理を読む

コマンド `#print axioms t` は、定理 `t` が使用する公理を、その証明のすべての補題を通じてリストします。 F1、@sec:what-lean-checks は `sorry` を見つけるために使用しました。ここでは、この章と Mathlib のいくつかの定理について説明します。

```lean
theorem F4.and_swap2 (p q : Prop) (h : p ∧ q) : q ∧ p := ⟨h.2, h.1⟩
#print axioms F4.and_swap2
theorem F4.funext_use : (fun x : ℕ => 0 + x) = (fun x => x) := by
  funext x
  simp
#print axioms F4.funext_use
#print axioms Nat.add_comm
#print axioms Nat.Prime.two_le
#print axioms Classical.em
#print axioms irrational_sqrt_two
```

```text
'F4.and_swap2' does not depend on any axioms
'F4.funext_use' depends on axioms: [propext, Quot.sound]
'Nat.add_comm' does not depend on any axioms
'Nat.Prime.two_le' depends on axioms: [propext]
'Classical.em' depends on axioms: [propext, Classical.choice, Quot.sound]
'irrational_sqrt_two' depends on axioms: [propext, Classical.choice, Quot.sound]
```

@fig:tac-axioms はこれらの結果を表にまとめます。 `F4.funext_use` の証明では、`Quot.sound` から `funext` まで、および `simp` が使用する補題を通じて `propext` を使用します。公理を使用しない証明は、厳密な意味では建設的です。つまり、それは計算です。 F1 と同様に、Mathlib は除外された中間部分を自由に使用するため、ほとんどの Mathlib は 3 つすべてを使用します。リストには、どの証明が建設的であるかが示され、`sorry` および証明によってもたらされるその他の公理が示されます。このステートメントが意図したものであるかどうかは示されません。

::: figure fig:tac-axioms {fig=f4-tac-axioms width=1.0}
`#print axioms` が報告する 8 つの定理で使用される公理。黒点は、定理が公理を使用していることを意味します。 2 つの証明では何も使用せず、4 つは 3 つすべてを使用しています。最後の行 (`native_decide` による証明) も、コンパイルされたコードを表す公理を使用しています。
:::

## 決定してnative_decide

一部のステートメントは計算によって決定できます。それは、小さな数に関するステートメントや有限セットに関するステートメントです。戦術 `decide` はステートメントの `Decidable` インスタンスを見つけ、カーネルはそれを `true` に評価します。カーネルは項を使って計算するため、この点では遅く、小さな入力に対してのみ機能します。戦術 `native_decide` は、同じ計算をマシンコードにコンパイルして実行します。

```lean
theorem F4.prime_97 : Nat.Prime 97 := by decide
theorem F4.prime_big : Nat.Prime 1000003 := by native_decide
theorem F4.prime_norm : Nat.Prime 1000003 := by norm_num
#print axioms F4.prime_97
#print axioms F4.prime_big
#print axioms F4.prime_norm
```

```text
'F4.prime_97' depends on axioms: [propext, Classical.choice, Quot.sound]
'F4.prime_big' depends on axioms: [propext, Classical.choice, Quot.sound, F4.prime_big._native.native_decide.ax_1_1]
'F4.prime_norm' depends on axioms: [propext, Classical.choice, Quot.sound]
```

`native_decide` による証明には新しい公理があります。カーネルはマシンコードを実行できないため、Lean はコンパイルされた計算が `true` を返したという公理を追加し、証明ではそれを使用します。この公理は、コンパイラーとそれが呼び出すコードを @fig:tac-pipeline の信頼できる部分に移動します。 `norm_num` による証明にはそのような公理はありません。カーネルがチェックする証明書を構築するため、必要なのは 3 つの標準的な公理だけです。 Mathlib は証明で `native_decide` を受け入れません。

::: check chk:tac-kernel
1. 新しい戦術にはバグがあり、間違った証明項を作成します。使用するとどうなりますか?
2. なぜエンジンは、用語に型があるかどうかを確認するだけでなく、用語のタイプとステートメントを比較するのでしょうか?
3. 定理は`Classical.choice`を使用します。その証明は建設的ではないということになりますか？
:::
