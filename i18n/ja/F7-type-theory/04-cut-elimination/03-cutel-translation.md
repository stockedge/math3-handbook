---
title: 自然演繹と数列
---

このセクションでは、第 3 章の証明項、つまり自然演繹の導出を LJ + Cut の導出に変換し、またその逆の変換を行い、カットがどこから来たのかを示します。

全体を通して、$\Gamma = A_1, \ldots, A_n$ と $g$ は別個の変数のコンテキスト $x_1 : A_1, \ldots, x_n : A_n$ であるため、証明項 $M$ と $g \vdash M : C$ は、仮定 $\Gamma$ (@thm:cuho-curry-howard) からの $C$ の導出になります。

## 用語から後続へ

導入は接続詞の正しいルールになります。タイプ $A$ (@sec:cuho-normalization の表記) の主要部分 $N$ による消去 $E[N]$ は、$A$ の左側のルールになります。 $N$ が変数 $y$ の場合、$A$ はすでに左側にあり、左側のルールがそれに作用します。それ以外の場合、$N$ を導出すると $\Gamma \Rightarrow A$ が得られ、$A$ をカットすると $A$ が左側に配置されます。

::: theorem thm:cutel-translation (自然控除とLJ)
1. $g \vdash M : C$ の場合、$\Gamma \Rightarrow C$ は LJ + Cut で導出され、主要部分が変数ではない $M$ の各消去ごとに 1 つのカットが含まれます。
2. $\Gamma \Rightarrow C$ に LJ + Cut の導出がある場合、証明項 $M$ の場合は $g \vdash M : C$、導出にカットがない場合は、$M$ が正常です。

したがって、$\Gamma \Rightarrow C$ は、$C$ が $\Gamma$ から直観的に導出される場合に限り、LJ + Cut で導出可能です。
:::

::: proof
パート 1、$M$ の誘導による。 $C$ 型の変数は、$\Gamma$ の $C$ を含む $\Gamma \Rightarrow C$ を与え、これが @lem:cutel-identity によって導出されます。 $M = \lambda x{:}A.N$ の場合、帰納法仮説により $N$ から $\Gamma, A \Rightarrow B$ が得られ、$\mathrm{R}{\to}$ から $\Gamma \Rightarrow A \to B$ が得られます。 $\mathrm{R}{\wedge}$、$\mathrm{R}{\vee}_1$、$\mathrm{R}{\vee}_2$ では、ペアとインジェクションも同様に行われます。

$M = E[N]$ を、主要部分 $N$ が変数 $y : A$ である消去法とし、したがって $\Gamma = \Gamma', A$ とします。 $M = y P$ と $A = B \to C$ の場合、帰納法仮説は $P$ から $\Gamma \Rightarrow B$ を与え、@lem:cutel-identity は $\Gamma', C \Rightarrow C$ を与え、$\mathrm{L}{\to}$ は $\Gamma \Rightarrow C$ を与えます。 $M = \operatorname{fst} y$ と $A = C \wedge B$ の場合、アイデンティティ $\Gamma', C, B \Rightarrow C$ 上の $\mathrm{L}{\wedge}$ は $\Gamma \Rightarrow C$ となり、$\operatorname{snd} y$ は同じになります。 $M = \operatorname{abort}_C y$ の場合、$A = \bot$ および $\mathrm{L}{\bot}$ は $\Gamma \Rightarrow C$ になります。 $M = \operatorname{case} y \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} z \Rightarrow N_2$ と $A = B_1 \vee B_2$ の場合、帰納法仮説により $\Gamma, B_1 \Rightarrow C$ および $\Gamma, B_2 \Rightarrow C$ が得られます。次に、$\mathrm{L}{\vee}$ は $A$ の 2 つのコピーを含む $\Gamma, A \Rightarrow C$ を生成し、短縮 (@thm:cutel-admissible) は $\Gamma \Rightarrow C$ を生成します。

主要部分 $N$ が変数でない場合、帰納仮説により $N$ から $\Gamma \Rightarrow A$ が得られます。 $y$ の代わりに $A$ の新しいコピーを使用して前の段落を構築すると、$\Gamma, A \Rightarrow C$ が得られます。 $M$ の他の部分から派生したものは、弱体化 (@lem:cutel-weaken) することで追加の $A$ を取得します。 $A$ をカットすると $\Gamma \Rightarrow C$ になります。カットが行われるのはここだけです。証明では、@thm:cutel-admissible と @lem:cutel-weaken が LJ に与える収縮と弱化を使用します。 LJ ではカット ルールを使用しても同じ証明が機能します。これは、カット ルールの前提と結論に同じコンテキストがあるためです。

パート 2 では、導出に関する帰納法による、各ルールの用語を示します。 $\mathrm{Ax}$ は、タイプ $p$ の $g$ の変数を与え、$\mathrm{L}{\bot}$ は、変数 $y : \bot$ の $\operatorname{abort}_C y$ を与えます。適切なルールが導入をもたらします。左側のルールでは、$y : A$ を主式の $g$ の変数とし、$g'$ をそれを除いたコンテキスト $g$ とします。 $\mathrm{L}{\wedge}$ の前提に、$A = B \wedge D$ があり、$g', x_1 : B, x_2 : D$ に $N$ という用語がある場合は、$N[x_1 := \operatorname{fst} y][x_2 := \operatorname{snd} y]$ を取得します。 $\mathrm{L}{\vee}$ の敷地内に $N_1$ および $N_2$ という用語がある場合は、$\operatorname{case} y \operatorname{of} \operatorname{inl} x_1 \Rightarrow N_1 \mid \operatorname{inr} x_2 \Rightarrow N_2$ を取得します。 $\mathrm{L}{\to}$ の敷地に $A = B \to D$ があり、$g$ の $S$ および $g', x : D$ の $N$ という用語がある場合は、$N[x := y S]$ を取得します。 $g$ の $N$ および $g, x : D$ の $P$ を前提条件として $D$ をカットすると、$(\lambda x{:}D.P) N$ が得られます。各用語は、第 3 章の入力規則と置換補題 (@prop:stlc-substitution) により、タイプ $C$ を持ちます。

導出にカットがない場合、この構築で行われるすべての削除は、変数 $y$ を主要な部分として、$\operatorname{fst} y$、$\operatorname{snd} y$、$y S$、$y$ のケース、または $y$ の中止になります。置換では、変数の代わりに項 $\operatorname{fst} y$、$\operatorname{snd} y$、および $y S$ のみが配置されます。したがって、$M$ のすべての消去の大部分は変数または最初の 3 種類の消去であり、決して導入、ケース、中止ではなく、$M$ には回り道がありません (@def:cuho-detour)。

定理の最後の文は、パート 1、2、および @thm:cuho-curry-howard に続きます。
:::

::: lean thm:cutel-translation
:::

最初の部分は関数 `FromTerm` で、用語のタイプをチェックして `fromTerm` を呼び出します。 `fromTerm` のヘルパー `left` は、証明のように、消去用の左側のルールを構築します。主要部分が変数ではない場合、その型のカットが最初に行われ、`left` はそれによって他の部分の導出を弱めます。

```go file=examples/F7/seq/translate.go region=cutel-from-nd
// fromTerm is FromTerm for a term that has a type in g, and so has each of its parts.
func fromTerm(g cuho.Context, m *cuho.Term) *Deriv {
    gamma := make([]*P, len(g))
    for i, b := range g {
        gamma[i] = b.Type
    }
    c, _ := cuho.TypeOf(g, m)
    ext := func(x string, a *P) cuho.Context {
        return append(append(cuho.Context{}, g...), cuho.Binding{Name: x, Type: a})
    }
    switch m.Kind {
    case cuho.Var:
        return Id(without(gamma, c), c)
    case cuho.Lam:
        return mk(gamma, c, RImp, nil, fromTerm(ext(m.X, m.T), m.M))
    case cuho.Pair:
        return mk(gamma, c, RAnd, nil, fromTerm(g, m.M), fromTerm(g, m.N))
    case cuho.Inl:
        return mk(gamma, c, ROr1, nil, fromTerm(g, m.M))
    case cuho.Inr:
        return mk(gamma, c, ROr2, nil, fromTerm(g, m.M))
    }
    // an elimination: the left rule for its major premise, of type a. If the major premise is a variable, a is in Γ
    // and the left rule acts on it. Otherwise a cut on a comes first, whose right premise Γ, a ⇒ C ends with the
    // left rule.
    a, _ := cuho.TypeOf(g, m.M)
    if m.M.Kind == cuho.Var {
        return left(g, gamma, m, a, c, false)
    }
    return mk(gamma, c, Cut, a, fromTerm(g, m.M), left(g, with(gamma, a), m, a, c, true))
}
```

2 番目の部分は、ファイル `translate.go` の関数 `ToTerm` で、ルールごとに証明ルールに従い、新しい変数に満たす順序で $x_1$、$x_2$、... という名前を付けます。

## カットは回り道だ

@fig:cuho-detour の $\lambda x{:}p \wedge q.\operatorname{fst} \langle \operatorname{snd} x, \operatorname{fst} x \rangle$ という用語を考えてみましょう。その削除 $\operatorname{fst}$ は主要な部分としてペアを持っているため、変換はペアのタイプ $q \wedge p$ で 1 つのカットを作成します。コマンド `seq -cut` は閉じた用語を翻訳し、その導出を出力します。

```text
R→   ⇒ p ∧ q → q
  Cut  p ∧ q ⇒ q   cut formula q ∧ p
    R∧   p ∧ q ⇒ q ∧ p
      L∧   p ∧ q ⇒ q
        Ax   p, q ⇒ q
      L∧   p ∧ q ⇒ p
        Ax   p, q ⇒ p
    L∧   p ∧ q, q ∧ p ⇒ q
      Ax   p ∧ q, q, p ⇒ q
rules 9, cuts 1
```

カットの左側の前提は $\mathrm{R}{\wedge}$ ($q \wedge p$ の導入) で終了し、右側の前提は $\mathrm{L}{\wedge}$ が $q \wedge p$ に作用する (削除) で終了します。一般に、第 1 種の迂回路 (@def:cuho-detour) は、同じ接続詞の導入が主な部分を占める消去です。したがって、そのカットには、カット式の右ルールで終わる左前提と、左ルールで終わる右前提があります。 @sec:cutel-hauptsatz は、このようなカットを *プリンシパル* と呼び、リダクション ステップで迂回路が削除されるため、カット式の一部をカットすることによって削除します。

すべてのカットが回り道であるわけではありません。 $\lambda x{:}(p \to q) \wedge (p \to r).\lambda y{:}p.\langle \operatorname{fst} x\, y, \operatorname{snd} x\, y \rangle$ という用語は通常のものですが、その 2 つのアプリケーションには変数ではない主要部分 $\operatorname{fst} x$ と $\operatorname{snd} x$ があります。コマンド `seq -cut` は、$p \to q$ と $p \to r$ の 2 つのカットを含む $21$ ルールの派生を作成します。彼らの左側の敷地は、右側のルールではなく、$\mathrm{L}{\wedge}$ で終わります。それらを削除すると、用語が同じ通常の用語である $11$ ルールの派生が得られます。後続微積分の左側のルールは左側の式にのみ作用しますが、自然演繹の消去は別の消去の結論に作用します。翻訳のカットによってこの違いが補われます。

::: check chk:cutel-translation
1. 翻訳では、$\lambda x{:}p \to q.\lambda y{:}q \to r.\lambda z{:}p.y (x z)$ という用語が何カットされますか?なぜ？
2. @thm:cutel-translation のパート 2 は、$x_1 : p \wedge q$ を使用した @sec:cutel-sequents の $p \wedge q \Rightarrow q \wedge p$ の導出に与えられる用語はどれですか?
3. 導出は、その前提が $\Rightarrow p \to p$ および $p \to p \Rightarrow p \to p$ を導出する $p \to p$ のカットで終了します。パート 2 ではどの Redex が提供されますか?
:::
