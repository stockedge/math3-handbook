---
title: 単純に型付けされた λ 計算
---

このセクションでは、単純な型、型付けコンテキスト、および型付け判定と、それを導き出す 3 つのルールを定義します。 It gives the rules in two styles, with a type on each bound variable after Church and with untyped terms after Curry, and it ends with products and sums.

## タイプとコンテキスト

::: definition def:stlc-type (シンプルタイプ)
基本型 $o, o', o'', \dots$ のセットと型変数 $\alpha, \beta, \gamma, \dots$ のセットを修正します。どちらも原子です。 **単純な型** は、これら 2 つのルールによって構築された式です。

1. すべての原子は単純型です。
2. $A$ と $B$ が単純型の場合、$A \to B$ は単純型です。

$A \to B$ は、$A$ から $B$ までの関数のタイプです。 The arrow groups to the right: $A \to B \to C$ is $A \to (B \to C)$, the type of the functions that take an argument of type $A$ and give a function of type $B \to C$.
:::

::: lean def:stlc-type
:::

The simple types are built as the formulas of propositional logic are, with the atoms as the propositional variables and the arrow as the one connective.したがって、すべての型に関するステートメントは [[式への帰納|式への帰納]] によって証明されます。タイプはツリーであり、2 つのタイプが同じツリーである場合は同等です。基本型は、Leanの型 `Nat` などの特定のセットを表し、型変数は任意の型を表します。これらは、項の型が計算される @sec:stlc-inference で必要になります。

::: definition def:stlc-context (コンテキストの入力)
**型付けコンテキスト**は、型を持つ変数の有限リスト $\Gamma = x_1 : A_1, \dots, x_n : A_n$ であり、変数 $x_1, \dots, x_n$ は異なります。セットされた $\{ x_1, \dots, x_n \}$ は、$\Gamma$ のドメイン $\operatorname{dom}(\Gamma)$ です。変数 $x \notin \operatorname{dom}(\Gamma)$ の場合、コンテキスト $\Gamma, x : A$ は、最後に $x : A$ が追加された $\Gamma$ になります。 The empty context is written as nothing: $\vdash M : A$ means $\emptyset \vdash M : A$.
:::

::: lean def:stlc-context
:::

自然演繹証明の仮説が証明が仮定する公式をリストするのと同様に、コンテキストは項の自由変数のタイプをリストします。各変数は 1 回出現するため、以下のルールではリストの順序は重要ではありません。

## ルール

Church スタイルの項は、各バインド変数の型を持つ @def:ulc-term の純粋な λ 項です。
$$ M, N ::= x \mid \lambda x{:}A.M \mid M N. $$
The free variables, α-equivalence, substitution and β-reduction are as in Chapter 1, and the type on a $\lambda$ stays where it is: $(\lambda x{:}A.M)N \to_\beta M[x := N]$.バインドされた変数の名前を変更すると、その型が維持されるため、$\lambda x{:}A.x =_\alpha \lambda y{:}A.y$ になります。カリーのスタイルの用語は、第 1 章の純粋な λ 用語そのものです。

::: definition def:stlc-typing (タイピング判定)
**型判定**はステートメント $\Gamma \vdash M : A$ であり、「$M$ はコンテキスト $\Gamma$ 内で型 $A$ を持っています」と読み取られます。 3 つのルールで構築された有限ツリーの結論である場合、その判断は教会スタイルの **単純に型付けされた λ 計算**で導き出すことができます。
$$ \begin{gathered} \dfrac{}{\Gamma \vdash x : A}\ \mathrm{var}\ (x : A \text{ in } \Gamma) \qquad \dfrac{\Gamma, x : A \vdash M : B}{\Gamma \vdash \lambda x{:}A.M : A \to B}\ {\to}\mathrm{I} \\[1ex] \dfrac{\Gamma \vdash M : A \to B \quad \Gamma \vdash N : A}{\Gamma \vdash M N : B}\ {\to}\mathrm{E} \end{gathered} $$
where in ${\to}\mathrm{I}$ the variable $x$ is not in $\operatorname{dom}(\Gamma)$. Such a tree is a typing derivation. In the style of Curry, $M$ and $N$ are pure λ-terms, and the rule ${\to}\mathrm{I}$ concludes $\Gamma \vdash \lambda x.M : A \to B$ from $\Gamma, x : A \vdash M : B$. A term $M$ is typable if $\Gamma \vdash M : A$ is derivable for some $\Gamma$ and $A$.
:::

::: lean def:stlc-typing
:::

The judgement $\Gamma \vdash M : A$ uses the sign $\vdash$ of F2, where $\Gamma \vdash \varphi$ says that $\varphi$ is derivable from $\Gamma$. The match is not a pun.用語が型付け導出から消去された場合、ルールは暗黙の F2 ルールになります。var は仮定、${\to}\mathrm{I}$ は $\to$ の導入、${\to}\mathrm{E}$ は法則です。 The names of the rules come from there, and Chapter 3 is about this match.

${\to}\mathrm{I}$ の条件 $x \notin \operatorname{dom}(\Gamma)$ は、項が α 等価まで考慮されるため、コストはかかりません。ルールが適用される前に、$\lambda x{:}A.M$ のバインドされた変数の名前を $\operatorname{dom}(\Gamma)$ の外部の変数に変更できます。 So $x : o \vdash \lambda x{:}o \to o.x : (o \to o) \to o \to o$ is derived as the judgement for $\lambda x'{:}o \to o.x'$.

@fig:stlc-rules sets out the three rules. Each rule has one form of term below the line, so the last rule of a derivation of $\Gamma \vdash M : A$ is fixed by the form of $M$. The rules are syntax-directed. This is what makes the checker of F4 an algorithm. To find the type of $M$, apply the one rule that fits $M$, and find the types of the parts of $M$ in the same way.

::: figure fig:stlc-rules {fig=f7-stlc-rules width=1.0}
The three rules of the simply typed λ-calculus. Each box has the premises above the line and the conclusion below it. The form of the term in the conclusion, a variable, a $\lambda$ or an application, picks the rule; the type of the conclusion is built from the types of the premises.
:::

Here is the derivation of $\vdash \lambda f{:}o \to o.\lambda x{:}o.f(f x) : (o \to o) \to o \to o$, with $\Gamma$ for the context $f : o \to o, x : o$:
$$ \dfrac{\dfrac{\dfrac{\dfrac{}{\Gamma \vdash f : o \to o}\ \mathrm{var} \qquad \dfrac{\dfrac{}{\Gamma \vdash f : o \to o}\ \mathrm{var} \quad \dfrac{}{\Gamma \vdash x : o}\ \mathrm{var}}{\Gamma \vdash f x : o}\ {\to}\mathrm{E}}{\Gamma \vdash f(f x) : o}\ {\to}\mathrm{E}}{f : o \to o \vdash \lambda x{:}o.f(f x) : o \to o}\ {\to}\mathrm{I}}{\vdash \lambda f{:}o \to o.\lambda x{:}o.f(f x) : (o \to o) \to o \to o}\ {\to}\mathrm{I} $$
Read from the bottom, each step takes the one rule that fits the term. The rule ${\to}\mathrm{I}$ is used twice for the two $\lambda$, which moves $f$ and $x$ into the context, then ${\to}\mathrm{E}$ for each application and var for each variable. @fig:stlc-opening が示すように、導出は項のツリーの形状をしています。

::: algorithm alg:stlc-check (Type checking in the style of Church)
Input: a context $\Gamma$ and a term $M$ in the style of Church. Output: a derivation of $\Gamma \vdash M : A$ for some $A$, or the rule that fails.

1. If $M$ is a variable $x$, look up $x$ in $\Gamma$. If $x : A$ is in $\Gamma$, the derivation is the rule var with the conclusion $\Gamma \vdash x : A$;それ以外の場合は var で失敗します。
2. If $M = \lambda x{:}A.P$, find a derivation of $\Gamma, x : A \vdash P : B$ by this algorithm, renaming $x$ first if it is in $\operatorname{dom}(\Gamma)$. Add the rule ${\to}\mathrm{I}$ below it, with the conclusion $\Gamma \vdash M : A \to B$.
3. $M = P Q$ の場合、$\Gamma \vdash P : C$ と $\Gamma \vdash Q : A$ の派生を見つけます。 $C$ が矢印タイプでない場合、または $C = A' \to B$ と $A' \ne A$ の場合は、${\to}\mathrm{E}$ で失敗します。それ以外の場合は、2 つの導出をルール ${\to}\mathrm{E}$ の上に置き、結論は $\Gamma \vdash P Q : B$ になります。
:::

::: lean alg:stlc-check
:::

パッケージの関数`Check`がこのアルゴリズムです。コンテキストをリストとして保持し、後のエントリが同じ名前を持つ以前のエントリを非表示にします。これには、手順 2 の名前変更の効果があります。そのため、印刷されたコンテキストでは名前を繰り返すことができ、後のエントリが重要になります。各エラーには、失敗したルールと適合しないタイプが示されます。

```go file=examples/F7/stlc/check.go region=stlc-check
// Check finds the type of m in the context g and returns its derivation, or
// an error that names the first rule that cannot be applied.
func Check(g Context, m *Term) (*Deriv, error) {
    d := &Deriv{Ctx: g, Term: m}
    switch m.Kind {
    case Var:
        a, ok := g.lookup(m.Name)
        if !ok {
            return nil, fmt.Errorf("(var) %s is not in the context", m.Name)
        }
        d.Rule, d.Type = "var", a
    case Lam:
        p, err := Check(g.extend(m.Name, m.Ann), m.M)
        if err != nil {
            return nil, err
        }
        d.Rule, d.Type, d.Premises = "→I", Fn(m.Ann, p.Type), []*Deriv{p}
    case App:
        p, err := Check(g, m.M)
        if err != nil {
            return nil, err
        }
        q, err := Check(g, m.N)
        if err != nil {
            return nil, err
        }
        if p.Type.Kind != Arrow {
            return nil, fmt.Errorf("(→E) %s has type %s, not a function type", m.M, p.Type)
        }
        if !TEqual(p.Type.L, q.Type) {
            return nil, fmt.Errorf("(→E) %s needs an argument of type %s, but %s has type %s",
                m.M, p.Type.L, m.N, q.Type)
        }
        d.Rule, d.Type, d.Premises = "→E", p.Type.R, []*Deriv{p, q}
```

`ExampleCheck` は、@fig:stlc-opening の項と型のない 2 つの項をチェックします。導出は、最初に結論が表示され、その結論の下に各前提が 1 歩進んで出力され、各行の先頭に括弧内のルールが表示されます。

```text
(→I) ⊢ λf:o → o.λx:o.f(fx) : (o → o) → o → o
  (→I) f:o → o ⊢ λx:o.f(fx) : o → o
    (→E) f:o → o, x:o ⊢ f(fx) : o
      (var) f:o → o, x:o ⊢ f : o → o
      (→E) f:o → o, x:o ⊢ fx : o
        (var) f:o → o, x:o ⊢ f : o → o
        (var) f:o → o, x:o ⊢ x : o
 <nil>
(→E) x has type o, not a function type
(→E) x needs an argument of type o, but x has type o → o
```

`<nil>` 行は、最初の項の空のエラーです。最後の 2 行は、$\lambda x{:}o.x x$ と $\lambda x{:}o \to o.x x$ のエラーです。 @sec:stlc-why が主張したように、$x$ にどのようなタイプが指定されても、これら 2 つのエラーのいずれかが発生します。パッケージのコマンド `stlc` はリーダーによって入力された用語に対してチェッカーを実行するため、`examples` で実行される `go run ./F7/stlc/cmd/stlc 'λf:o->o.λx:o.f(fx)'` は上記の導出を出力します。

## 教会とカレー

Church のスタイルでは、用語はそのバインドされた変数の型を持ち、次のセクションの @prop:stlc-unique-type は、与えられたコンテキスト内で最大 1 つの型を持つことを証明します。カリーのスタイルでは、用語には多くの種類があります。教会スタイルの用語 $M$ の消去 $|M|$ は、タイプ $|x| = x$、$|\lambda x{:}A.M| = \lambda x.|M|$、および $|M N| = |M|\,|N|$ が削除された純粋な用語です。 Church スタイルの派生は、ルールが 1 対 1 に一致するため、その中のすべての用語が消去されると、Curry スタイルの派生になります。逆に、$\Gamma \vdash P : A$ のカリー形式の派生は、$|M| = P$ および $\Gamma \vdash M : A$ を含む教会形式の項 $M$ を与えます。 $P$ の各 $\lambda x$ に、派生のルール ${\to}\mathrm{I}$ が $x$ に与える型を書き込みます。つまり、カリー流の判決は教会流の判決を抹消したことになる。

@fig:stlc-church-curry は両方のスタイルで 1 つの用語を示します。カリー形式の用語は、型変数を備えた $\alpha \to \beta \to \alpha$ 型を持ち、その型が持つすべての型は $A \to B \to A$ の形式になります。 Lean は Church のスタイルで機能します。`fun (x : Nat) => x` では、バインドされた変数の型が用語の一部です。しかし、Leanでは、`fun x => x + 1` のようにユーザーが型を省略することもでき、その後、カリー形式の用語の @sec:stlc-inference のように、エラボレータが型を見つけます。第 5 章では、1 つの教会スタイルの用語でアイデンティティのすべてのタイプ $A \to A$ を一度に表すタイプ $\forall \alpha.\,A$ を追加します。

::: figure fig:stlc-church-curry {fig=f7-stlc-church-curry width=1.0}
2つのスタイルで1つのターム。左は、Church のスタイルで、$\lambda x{:}o.\lambda y{:}o \to o.x$ には $o \to (o \to o) \to o$ という 1 つのタイプがあります。そうです、Curry スタイルの消去 $\lambda x.\lambda y.x$ は、最も一般的なタイプ $\alpha \to \beta \to \alpha$ を持ち、@sec:stlc-inference という意味での主要なタイプです。それぞれの型は、$\alpha$ と $\beta$ の型を入力することによって取得されます。左側のチャーチタイプは$\alpha := o$、$\beta := o \to o$のケースです。
:::

## 積と和

さらに 2 つの形式のタイプ、$A \times B$ と $A + B$ により、ペアが追加され、2 つのケースの間で選択が可能になります。それらはLean(`Prod`と`Sum`)のタイプ`A × B`と`A ⊕ B`であり、第3章では接続詞と論理和になります。条件は次のとおりです
$$ M ::= \dots \mid \langle M, N \rangle \mid \operatorname{fst} M \mid \operatorname{snd} M \mid \operatorname{inl}_B M \mid \operatorname{inr}_A M \mid \operatorname{case} M \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2, $$
ここで、最後の形式では、$x$ は $N_1$ にバインドされ、$y$ は $N_2$ にバインドされます。ルールは次のとおりです
$$ \dfrac{\Gamma \vdash M : A \quad \Gamma \vdash N : B}{\Gamma \vdash \langle M, N \rangle : A \times B}\ {\times}\mathrm{I} \qquad \dfrac{\Gamma \vdash M : A \times B}{\Gamma \vdash \operatorname{fst} M : A}\ {\times}\mathrm{E}_1 \qquad \dfrac{\Gamma \vdash M : A \times B}{\Gamma \vdash \operatorname{snd} M : B}\ {\times}\mathrm{E}_2 $$
$$ \begin{gathered} \dfrac{\Gamma \vdash M : A}{\Gamma \vdash \operatorname{inl}_B M : A + B}\ {+}\mathrm{I}_1 \qquad \dfrac{\Gamma \vdash M : B}{\Gamma \vdash \operatorname{inr}_A M : A + B}\ {+}\mathrm{I}_2 \\[8pt] \dfrac{\Gamma \vdash M : A + B \quad \Gamma, x : A \vdash N_1 : C \quad \Gamma, y : B \vdash N_2 : C}{\Gamma \vdash \operatorname{case} M \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2 : C}\ {+}\mathrm{E} \end{gathered} $$
そして、削減にはさらに 4 つのステップがあり、導入で構築されたものを分解する方法ごとに 1 つずつあります。
$$ \begin{gathered} \operatorname{fst} \langle M, N \rangle \to M, \qquad \operatorname{snd} \langle M, N \rangle \to N, \\ \operatorname{case} (\operatorname{inl}_B M) \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2 \to N_1[x := M], \end{gathered} $$
$\operatorname{inr}_A M$ と $N_2[y := M]$ も同様です。 $\operatorname{inl}_B M$ のタイプ $B$ は合計の残りの半分であり、$M$ という用語には表示されません。これにより、各教会スタイルの用語には再び最大 1 種類が含まれるようになります。積は和よりも強く結合し、両方とも矢印よりも強く結合するため、$o \times o \to o + o$ は $(o \times o) \to (o + o)$ になります。

パッケージのパーサーは、$\operatorname{inl}_B M$ に対して `inl[B] M` を使用してこれらのフォームを読み取り、`Check` には各ルールのケースがあります。 `ExampleParse` は、ペアの半分を交換する関数と合計の両側を交換する関数をチェックします。

```text
λp:o × o.⟨snd p, fst p⟩ : o × o → o × o <nil>
λs:o + o.case s of inl x ⇒ inr[o] x | inr y ⇒ inl[o] y : o + o → o + o <nil>
```

この章の定理は、アイデアを伝える矢印についてのみ述べられ、証明されています。 @exr:stlc-products は、@sec:stlc-properties および @sec:stlc-tait の証明を製品に拡張します。

::: check chk:stlc-rules
1. $\vdash \lambda x{:}o.\lambda y{:}o \to o.y x : o \to (o \to o) \to o$ の型付け導出を記述します。
2. $x : o \to o \vdash x x : o$、$\ f : o \to o \vdash \lambda x{:}o.f x : o \to o$、$\ \vdash \lambda x{:}o.\lambda x{:}o \to o.x : o \to (o \to o) \to o$ のどれが導出可能ですか?
3. 教会風の用語 $M$ を $|M| = \lambda x.x$ と $\vdash M : (o \to o) \to o \to o$ と組み合わせてみましょう。
:::
