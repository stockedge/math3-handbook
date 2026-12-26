---
title: タイプとしての数式
---

このセクションでは、自然演繹の導出を第 2 章の型付き項と照合します。最初に暗黙的に照合しますが、照合はすでに完了しており、2 つのシステムが同じ公式を導出していることを証明します。 @sec:cuho-connectives は他の接続詞を追加します。

## 2 つのシステムを並べて表示

F2 の暗黙のルールと、第 2 章の $\lambda$ およびアプリケーションの入力ルールを次に示します。
$$ \begin{gathered} \dfrac{\begin{matrix} [A]^{n} \\ \vdots \\ B \end{matrix}}{A \to B}\ {\to}\mathrm{I}^{n} \qquad \dfrac{A \to B \quad A}{B}\ {\to}\mathrm{E} \\[8pt] \dfrac{\Gamma, x : A \vdash M : B}{\Gamma \vdash \lambda x{:}A.M : A \to B}\ {\to}\mathrm{I} \qquad \dfrac{\Gamma \vdash M : A \to B \quad \Gamma \vdash N : A}{\Gamma \vdash M N : B}\ {\to}\mathrm{E} \end{gathered} $$
入力規則から用語と文脈を消去すると、論理規則が得られます。用語は、導出によって何が行われるかを記録します。コンテキスト内の変数 $x$ は仮定であり、$x : A$ が $\Gamma$ にあるときに $\Gamma \vdash x : A$ を導出するルール var は、導出のリーフ $A$ です。ルール ${\to}\mathrm{I}$ はコンテキストから $x$ を削除し、$\lambda$ はそれをバインドします。これは、ラベル $n$ を持つ仮定の解除です。ルール ${\to}\mathrm{E}$ は手法であり、アプリケーション $M N$ は、$A \to B$ のどの派生と $A$ のどの派生を組み合わせるかを記録します。

変数の名前はラベルの役割を果たします。ラベルが異なる同じ式の 2 つの仮定は、異なるルールによって除外される可能性があり、変数によってそれらが区別されます。式 $p \to p \to p$ には、ラベルのみが異なる 2 つの派生があります。1 つは、一番下のルール ${\to}\mathrm{I}^{1}$ がリーフ $p$ を排出するものです。もう 1 つは、上位ルール ${\to}\mathrm{I}^{2}$ によって放電されます。これらは $\lambda x{:}p.\lambda y{:}p.x$ と $\lambda x{:}p.\lambda y{:}p.y$ という用語であり、異なる関数です。

## 証明条件

::: definition def:cuho-proof-term (証明項)
[[証明用語|証明用語]] は、第 2 章の教会スタイルの用語であり、その型は文法によって構築された式です。
$$ \begin{aligned} M ::= {} & x \mid \lambda x{:}A.M \mid M N \mid \langle M, N \rangle \mid \operatorname{fst} M \mid \operatorname{snd} M \mid \operatorname{inl}_B M \mid \operatorname{inr}_A M \\ &\mid \operatorname{case} M \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2 \mid \operatorname{abort}_A M. \end{aligned} $$
入力ルールは、@def:stlc-typing の var、${\to}\mathrm{I}$、${\to}\mathrm{E}$、積と合計の @sec:stlc-rules のルール、$A \times B$ の場合は $A \wedge B$ 、$A + B$ の場合は $A \vee B$ で記述され、$\bot$ の場合は 1 つのルールです。
$$ \dfrac{\Gamma \vdash M : \bot}{\Gamma \vdash \operatorname{abort}_A M : A}\ {\bot}\mathrm{E} $$
文脈 $\Gamma$ における $A$ の証明項は、$\Gamma \vdash M : A$ を伴う項 $M$ です。
:::

::: lean def:cuho-proof-term
:::

コンテキスト $\Gamma$ は、@def:stlc-context と同様、数式を含む個別の変数のリストです。 $\lambda$ と適用のみが出現する用語は、含意フラグメントの用語です。このセクションの残りの部分はこれらの用語についてであり、@sec:cuho-connectives はその他の用語を扱います。各用語前者には 1 つの型付け規則があるため、各用語は特定のコンテキスト内で最大 1 つの型を持ち、$\Gamma \vdash M : A$ の導出は、@prop:stlc-unique-type と同様に、$M$ によって決定されます。

## 導出から項へ、そしてその逆へ

導出から項へのマップは、結論から上に導出を読み取ります。ラベル $n$ の各仮定は変数 $x_n$ になります。ルールが適用されないという仮定により、その変数はコンテキスト内に保持されます。

::: algorithm alg:cuho-extract (Proof terms of derivations) {lean="none: the input is a derivation in the format of another volume, which is not defined in Lean"}
入力: @alg:pnd-check 形式の直感的な導出 $D$。出力: $\Delta \vdash M : A$ を使用したオープン仮定の証明項 $M$ およびコンテキスト $\Delta$。ここで、$A$ は $D$ の結論です。

1. $D$ が、ラベル $n$ を持つ $B$ の仮定である場合、$M = x_n$。以下のルールがラベル $n$ を解除しない場合は、存在しない限り、$x_n : B$ を $\Delta$ に追加します。 $n = 0$ の場合、または $x_n$ が別の式を含む $\Delta$ にある場合は、$x_n$ の代わりに $B$ に新しい変数 $u_k$ を式ごとに 1 つ使用します。
2. $D$ が、結論 $B \to C$ と前提導出 $D_1$ を持つ ${\to}\mathrm{I}^{n}$ で終わる場合、$M = \lambda x_n{:}B.M_1$ になります。ここで、$M_1$ は $D_1$ の項です。
3. $D$ が、前提導出 $B \to C$ の $D_1$ および $B$ の $D_2$ を持つ ${\to}\mathrm{E}$ で終わる場合、$M = M_1 M_2$ になります。
4. 他のルールについても、同様に @sec:cuho-connectives の表に示されている用語を使用します。
5. $D$ が RAA を使用する場合、失敗します。導出は直感的ではありません。

マップは、証明項 $M$ と $\Delta \vdash M : A$ から派生に戻ります。 $\Delta$ の変数にラベル $1, 2, \dots$ を順番に与え、各 $\lambda$ に外側から内側に次の空きラベルを与え、ステップ 1 から 4 を逆に行います。
:::

パッケージの関数 `Extract` が最初のマップです。

```go file=examples/F7/cuho/check.go region=cuho-extract
// Extract turns an intuitionistic derivation of examples/F2/nd into a proof term. The assumption with the label n
// becomes the variable xn, and each rule becomes its term former. An open assumption with the label 0, or with a
// label that an open assumption of another formula has, becomes a variable un instead, one for each formula.
// Extract also gives the context of the open assumptions.
func Extract(d *nd.Derivation) (*Term, Context, error) {
    var open Context
    var ext func(d *nd.Derivation, bound map[int]bool) (*Term, error)
    ext = func(d *nd.Derivation, bound map[int]bool) (*Term, error) {
        a := FromF2(d.Concl)
        x := func(i int) string { return fmt.Sprintf("x%d", d.Labels[i]) }
        with := func(ls ...int) map[int]bool {
            b := map[int]bool{}
            for k := range bound {
                b[k] = true
            }
            for _, l := range ls {
                b[l] = true
            }
            return b
        }
        var ms []*Term
        for k, s := range d.Sub {
            b := bound
            if d.Rule == "impI" {
                b = with(d.Labels[0])
            } else if d.Rule == "orE" && k > 0 {
                b = with(d.Labels[k-1])
            }
            m, err := ext(s, b)
            if err != nil {
                return nil, err
            }
            ms = append(ms, m)
        }
        switch d.Rule {
        case "hyp":
            if bound[d.Labels[0]] {
                return Va(x(0)), nil
            }
            for _, b := range open {
                if b.Type.String() == a.String() && (b.Name == x(0) || d.Labels[0] == 0 && b.Name[0] == 'u') {
                    return Va(b.Name), nil
                }
            }
            name := x(0)
            if _, used := open.lookup(name); used || d.Labels[0] == 0 {
                name = fmt.Sprintf("u%d", len(open)+1)
            }
            open = append(open, Binding{name, a})
            return Va(name), nil
        case "impI":
            return La(x(0), a.A, ms[0]), nil
        case "impE":
            return Ap(ms[0], ms[1]), nil
        case "andI":
            return &Term{Kind: Pair, M: ms[0], N: ms[1]}, nil
        case "andE1":
            return &Term{Kind: Fst, M: ms[0]}, nil
        case "andE2":
            return &Term{Kind: Snd, M: ms[0]}, nil
        case "orI1":
            return &Term{Kind: Inl, T: a.B, M: ms[0]}, nil
        case "orI2":
            return &Term{Kind: Inr, T: a.A, M: ms[0]}, nil
        case "orE":
            return &Term{Kind: Case, M: ms[0], X: x(0), N: ms[1], Y: x(1), P: ms[2]}, nil
        case "botE":
            return &Term{Kind: Abort, T: a, M: ms[0]}, nil
        }
        return nil, fmt.Errorf("the rule %s has no proof term: the derivation is not intuitionistic", d.Rule)
    }
    m, err := ext(d, map[int]bool{})
    if err != nil {
        return nil, nil, err
    }
    if _, err := TypeOf(open, m); err != nil {
        return nil, nil, err
    }
    return m, open, nil
}
```

関数 `Derive` はマップバックです。 `ExampleExtract` は、F2 形式の対偶 $(p \to q) \to (\neg q \to \neg p)$ の導出に基づいて両方のマップを実行します。その上部は、@sec:pnd-or-negation の $p \to q$ および $\neg q$ からの $\neg p$ の導出であり、上部から $1$、$2$、$3$ というラベルが付いた 3 つのルール ${\to}\mathrm{I}$ がその前提を満たしています。

```text
(impI 3 {(p → q) → (¬q → ¬p)} (impI 2 {¬q → ¬p} (impI 1 {¬p}
  (impE {⊥} (hyp 2 {¬q}) (impE {q} (hyp 3 {p → q}) (hyp 1 {p}))))))
```

プログラムは、用語とそのタイプを出力し、その後、`Derive` がその用語から構築する導出を出力します。

```text
λx3:p → q.λx2:¬q.λx1:p.x2 (x3 x1) : (p → q) → ¬q → ¬p
→I 1  (p → q) → ¬q → ¬p
  →I 2  ¬q → ¬p
    →I 3  ¬p
      →E  ⊥
        [2]  ¬q
        →E  q
          [1]  p → q
          [3]  p
```

この用語は証明を 1 行で示しています。$x_3 : p \to q$、$x_2 : \neg q$、$x_1 : p$ が与えられた場合、$x_3$ を $x_1$ に適用して $q$ を取得し、それに $x_2$ を適用して $\bot$ を取得します。 `Derive` が構築する導出は、下から番号が付けられたラベルを持つ入力であり、F2 のチェッカーは未解決の仮定なしでそれを受け入れます。

## 対応

::: proposition prop:cuho-proof-to-term (導出と用語)
1. $D$ が $A$ の直観的導出である場合、@alg:cuho-extract は項 $M$ と $\Delta \vdash M : A$ を含むコンテキスト $\Delta$ を与え、$\Delta$ の式は $D$ の開いた仮定の式になります。
2. $\Delta \vdash M : A$ の場合、マップは $A$ の直観的な導出を返します。その未解決の仮定には $\Delta$ の式があります。
3. 2 つのマップは、バインドされた変数の名前とラベルの数に至るまで、互いに逆になっています。
:::

::: proof
パート 1 は $D$ に関する帰納法によるもので、暗示の事例を示します。 $D$ が $B$ の仮定である場合、$M$ は、$\Delta$ が型 $B$ を与える変数であり、ルール変数は $\Delta \vdash M : B$ を導出します。 $D$ が ${\to}\mathrm{I}^{n}$ で終わり、結論が $B \to C$ である場合、$C$ の前提導出 $D_1$ は、帰納仮説による $\Delta_1 \vdash M_1 : C$ を伴う項 $M_1$ を持ちます。ここで、$\Delta_1$ は、$D_1$ の開いた仮定をリストします。ラベル $n$ の開いた仮定には、${\to}\mathrm{I}$ の副条件による式 $B$ があります。したがって、$\Delta_1$ は、$\Delta$ に $x_n : B$ を追加したものです (または、$D_1$ にそのような前提がない場合は、$\Delta$ 自体に、その後の弱体化によって @prop:stlc-weakening が追加されます)。ルール ${\to}\mathrm{I}$ は $\Delta \vdash \lambda x_n{:}B.M_1 : B \to C$ を与えます。 $D$ が ${\to}\mathrm{E}$ で終わる場合、2 つの前提導出は $\Delta_1 \vdash M_1 : B \to C$ と $\Delta_2 \vdash M_2 : B$ を与え、両方のコンテキストは $\Delta$ の一部であり、弱化と ${\to}\mathrm{E}$ は $\Delta \vdash M_1 M_2 : C$ を与えます。異なる式、異なる変数の 2 つの開いた仮定を与えるステップは、$\Delta$ をコンテキストに保ちます。

パート 2 は $\Delta \vdash M : A$ の導出に関する帰納法であり、各型付けルールは同じ名前のロジックのルールになります。ルール var は変数のラベルを持つリーフになり、${\to}\mathrm{E}$ はルール ${\to}\mathrm{E}$ になります。 $\lambda x{:}B.M_1$ のルール ${\to}\mathrm{I}$ は、$x$ のラベルを持つルール ${\to}\mathrm{I}$ になり、異なる変数のラベルが異なるため、$x$ のリーフを排出し、他は排出しません。パート 3 は、1 つのマップの各ステップが他のマップの 1 つのステップを元に戻すので成立します。
:::

::: lean prop:cuho-proof-to-term
:::

::: theorem thm:cuho-curry-howard (カリーとハワードの通信)
$\Gamma = B_1, \dots, B_k$ を式とします。次に、$x_1 : B_1, \dots, x_k : B_k \vdash M : A$ を伴う証明項 $M$ がある場合に限り、$\Gamma \vdash_{\mathrm{i}} A$ となります。特に、タイプとして読み取られる $A$ にクローズドタームがある場合に限り、$\vdash_{\mathrm{i}} A$ が使用されます。
:::

::: proof
$\Gamma \vdash_{\mathrm{i}} A$ の場合、$\Gamma$ のオープン仮定を使用して、$A$ の直感的な導出 $D$ を取得します。 @prop:cuho-proof-to-term のパート 1 では、$\Gamma$ の $\Delta$ の式を使用して $\Delta \vdash M : A$ が得られます。式 $B_i$ の $\Delta$ の各変数を $x_i$ に置き換えます。同じ式の 2 つの変数が 1 つになり、$M$ の型が維持されます。弱体化すると発生しない$x_i$が追加されます。逆に、パート 2 では、項を $A$ の直観的な導出に変換します。その公開仮定には $B_1, \dots, B_k$ 間の式があります。
:::

::: lean thm:cuho-curry-howard
:::

対応関係は各接続詞に当てはまります。@sec:cuho-connectives は、$\wedge$、$\vee$、および $\bot$ の証明の場合を示します。これは **カリー-ハワード対応** です。式は型であり、直観的な導出は証明項であり、導出可能な式は閉じた項を持つ型です。

::: check chk:cuho-correspondence
1. $p \to (q \to p)$ の導出の証明項を F2: `(impI 1 {p → (q → p)} (impI 2 {q → p} (hyp 1 {p})))` の形式で与えます。
2. $\lambda f{:}p \to q.\lambda x{:}p.f(f x)$ という用語の派生、または失敗するルールを教えてください。
3. $p \to p \to p \to p$ タイプのクローズ済み用語のうち、リデックスがないものがいくつありますか? ${\to}\mathrm{I}$ と仮定のみを使用する式の導出はいくつありますか?
:::
