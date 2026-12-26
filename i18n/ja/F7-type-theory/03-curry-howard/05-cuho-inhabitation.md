---
title: 居住
---

このセクションでは、特定のタイプについて、終了した用語、または存在しないという証明を求めます。 $\vee$ のない式については、通常の項による検索で答えが得られますが、失敗した検索ツリーは、パースの法則のような式に証明がない理由を説明します。

## 問題

$\vdash M : A$ を持つクローズターム $M$ があり、$M$ が $A$ の住民である場合、タイプ $A$ は *居住* します。 **居住問題** は、特定のタイプについて、そのタイプに居住しているかどうかを尋ねます。対応関係では、$\vdash_{\mathrm{i}} A$を決定する問題、直観論理の証明可能性の問題です。

@thm:cuho-normalization によって、$A$ に居住者がいる場合、通常の居住者が存在するため、検索では通常の用語のみを調べることができます。そして、@thm:cuho-subformula により、$A$ の通常の住民のすべての型は $A$ の部分式であるため、検索では $\operatorname{Sub}(A)$ の有限数の式のみが表示されます。このセクションでは、数式に $\vee$ がありません。 @sec:cuho-kripke はすべての公式を扱います。

## 目標と探求

検索は目標に基づいて機能します。 *目標* $\Gamma \vdash A$ は、式のセット $\Gamma$ と式 $A$ であり、$\Gamma$ の式ごとに 1 つの変数を持つコンテキストで $A$ の項を要求します。式のセットのみが重要です。同じ式の 2 つの変数は同じ場所で使用できます。

通常の項 (@lem:cuho-normal-shape) の形状は、目標を達成する方法を示します。 $A = B \to C$ の場合、用語は $\lambda x{:}B.N$ と解釈でき、目標は $\Gamma, B \vdash C$ になります。 $A = B \wedge C$ の場合、この用語はペアであると解釈でき、$\Gamma \vdash B$ と $\Gamma \vdash C$ の 2 つの目標があります。 $A$ が変数または $\bot$ の場合、用語はスパイン $x\,E_1 \cdots E_k$、またはスパイン $\bot$ の中止です。先頭の $x$ は $\Gamma$ のタイプ $H$ を持ち、削除 $E_1, \dots, E_k$ は $H$ の *パス* に従います。含意 $D \to D'$ では、パスは $D'$ に進み、引数 $D$ を要求します。結合 $D \wedge D'$ では、$\operatorname{fst}$ によって $D$ に、または $\operatorname{snd}$ によって $D'$ に進みます。パスは $A$ 自体で終わるか、$A$ が $\bot$ でない場合は $\bot$ で終わる必要があります。引数は同じ $\Gamma$ の新しい目標になります。

$B \to C$ の通常の用語もスパインである可能性があるため、$A$ が含意または接続詞である場合、その用語が $\lambda$ またはペアであると「みなされる」可能性があることはクレームです。以下の @thm:cuho-inhabitation-decidable の証明は、何も失われていないことを示しています。

::: algorithm alg:cuho-inhabit (住人を探す)
入力: $\vee$ を含まない式 $A$。出力: $A$ の閉じた正規項、または何も存在しないという答え、および検索ツリー。

1. ゴール $\vdash A$ をその上にある空のゴール リストで検索します。ゴール $\Gamma \vdash A$ を検索するには:
2. 目標がその上の目標リストにある場合は失敗します。
3. $A = B \to C$ の場合、$B$ の新しい変数 $x$ を使用して $\Gamma, B \vdash C$ を検索します。 $N$ が返された場合は、$\lambda x{:}B.N$ を返します。
4. $A = B \wedge C$ の場合は、$\Gamma \vdash B$ と $\Gamma \vdash C$ を検索します。 $N_1$ と $N_2$ を指定した場合は、$\langle N_1, N_2 \rangle$ を返します。
5. $A$ が変数または $\bot$ の場合、$\Gamma$ の各変数 $x$ を最新のものから順に取得し、$A$ で終わるか、$A \neq \bot$ の場合は $\bot$ で終わるタイプの各パスを取得します。このようなペアごとに、パスの引数のゴール $\Gamma \vdash D$ を検索します。それらのすべてが条件を指定した場合は、パスが $\bot \neq A$ で終了する場合はその周囲で中止してスパインを返します。
6. どの場合にも用語が与えられない場合は失敗します。

ステップ 3 ～ 5 では、ゴール $\Gamma \vdash A$ が、開始される検索の上記のゴールのリストに追加されます。
:::

::: lean alg:cuho-inhabit
:::

```go file=examples/F7/cuho/inhabit.go region=cuho-inhabit
// Inhabit searches for a closed term of the type a, a formula built with →, ∧ and ⊥. It gives the term, or nil if
// there is none, and the search tree. A goal Γ ⊢ A → B becomes Γ, x : A ⊢ B, and Γ ⊢ A ∧ B becomes two goals. For
// a goal Γ ⊢ p with p a variable or ⊥, each y : H of Γ is tried with each way of eliminating H down to p, or down
// to ⊥ followed by abort, the latest y first, and the arguments become goals in the same Γ. A goal that is already
// on the path from the root fails.
func Inhabit(a *Prop) (*Term, *Node, error) {
    for _, b := range Subformulas(a) {
        if b.Kind == Or {
            return nil, nil, fmt.Errorf("the search is for formulas without ∨")
        }
    }
    onPath := map[string]bool{}
    var search func(g Context, a *Prop) (*Term, *Node)
    search = func(g Context, a *Prop) (*Term, *Node) {
        k := key(g, a)
        n := &Node{Goal: k}
        if onPath[k] {
            n.Note = "repeats a goal above: fail"
            return nil, n
        }
        onPath[k] = true
        defer delete(onPath, k)
        switch a.Kind {
        case Imp:
            x := fmt.Sprintf("x%d", len(g)+1)
            m, kid := search(g.extend(x, a.A), a.B)
            n.Kids = []*Node{kid}
            if m == nil {
                n.Note = "λ" + x + ": fail"
                return nil, n
            }
            n.Note = "λ" + x
            return La(x, a.A, m), n
        case And:
            m1, k1 := search(g, a.A)
            n.Kids = []*Node{k1}
            if m1 == nil {
                n.Note = "pair: fail"
                return nil, n
            }
            m2, k2 := search(g, a.B)
            n.Kids = append(n.Kids, k2)
            if m2 == nil {
                n.Note = "pair: fail"
                return nil, n
            }
            n.Note = "pair"
            return &Term{Kind: Pair, M: m1, N: m2}, n
        }
        var tried []string
        for i := len(g) - 1; i >= 0; i-- {
            b := g[i]
            for _, q := range paths(b.Type) {
                abort := false
                switch {
                case Equal(q.target, a):
                case q.target.Kind == Bot && a.Kind != Bot:
                    abort = true
                default:
                    continue
                }
                m := Va(b.Name)
                ok := true
                for _, s := range q.steps {
                    switch s.kind {
                    case "fst":
                        m = &Term{Kind: Fst, M: m}
                    case "snd":
                        m = &Term{Kind: Snd, M: m}
                    default:
                        arg, kid := search(g, s.arg)
                        n.Kids = append(n.Kids, kid)
                        if arg == nil {
                            ok = false
                        } else {
                            m = Ap(m, arg)
                        }
                    }
                    if !ok {
                        break
                    }
                }
                if abort {
                    m = &Term{Kind: Abort, T: a, M: m}
                }
                tried = append(tried, b.Name)
                if ok {
                    n.Note = "try " + strings.Join(tried, ", then ") + ": " + m.String()
                    return m, n
                }
            }
        }
        if len(tried) == 0 {
            n.Note = "no hypothesis ends in " + a.String() + ": fail"
        } else {
            n.Note = "try " + strings.Join(tried, ", then ") + ": fail"
        }
        return nil, n
    }
    m, root := search(nil, a)
    return m, root, nil
}
```

`ExampleInhabit` は、各ノードの目標とメモを含む三段論法の検索ツリーを出力します。

```text
⊢ (p → q) → (q → r) → p → r   λx1
  p → q ⊢ (q → r) → p → r   λx2
    p → q, q → r ⊢ p → r   λx3
      p, p → q, q → r ⊢ r   try x2: x2 (x1 x3)
        p, p → q, q → r ⊢ q   try x1: x1 x3
          p, p → q, q → r ⊢ p   try x3: x3
term: λx1:p → q.λx2:q → r.λx3:p.x2 (x1 x3)
```

最初の 3 つのステップでは、目標が変数 $r$ になるまで、$\lambda$ を導入します。この場合、$r$ で終わる唯一の式は $q \to r$ であるため、この項は $q$ の引数に適用される $x_2$ となり、同じ推論により $q$ に対して $x_1 x_3$ が得られます。 @fig:cuho-openingさんが描いた言葉です。

## パースの法則

F2 は、パースの法則 $((p \to q) \to p) \to p$ には直観的な導出がない (@prop:psc-peirce-not-intuitionistic) ことを 3 つの真理値の表を使って証明しました。検索ツリーにはその理由が示されています。

```text
⊢ ((p → q) → p) → p   λx1: fail
  (p → q) → p ⊢ p   try x1: fail
    (p → q) → p ⊢ p → q   λx2: fail
      (p → q) → p, p ⊢ q   no hypothesis ends in q: fail
```

@fig:cuho-search は、このツリーを三段論法のツリーの隣に描画します。

::: figure fig:cuho-search {fig=f7-cuho-search width=1.0}
ルートが一番上にある @alg:cuho-inhabit の 2 つの検索ツリー。各ノードはゴール $\Gamma \vdash A$ であり、各エッジには検索の内容 (含意の $\lambda$、またはスパインの先頭の変数) がマークされます。左: 三段論法 $(p \to q) \to (q \to r) \to p \to r$。すべての目標が達成され、$\lambda x_1.\lambda x_2.\lambda x_3.x_2(x_1 x_3)$ という用語が端から読み取れます。右: パースの法則 $((p \to q) \to p) \to p$。$q$ で終わる仮説がないため、リーフ ゴール $(p \to q) \to p, p \vdash q$ は失敗し、失敗はルートに戻ります。
:::

::: proposition prop:cuho-peirce (Peirce's law is not inhabited)
The type $((p \to q) \to p) \to p$ has no closed term.つまり、$\nvdash_{\mathrm{i}} ((p \to q) \to p) \to p$。
:::

::: proof
クローズドタームがあるとします。 @thm:cuho-normalization によって、クローズド通常ターム $N$ があり、クローズドタームはスパイン、アボート、ケースではないため、@lem:cuho-normal-shape によって $N$ が導入となります。つまり、$N = \lambda x{:}(p \to q) \to p.N_1$と$x : (p \to q) \to p \vdash N_1 : p$です。 $p$ は変数であるため、$N_1$ という用語は導入ではありません。また、$\vee$ がないため、ケースでもありません。このコンテキストにおけるスパインにはヘッド $x$ があり、そのタイプは $(p \to q) \to p$ または $p$ です。 $\bot$ で終わるものはないため、$N_1$ は中止ではなく、$N_1 = x\,M$ は $x : (p \to q) \to p \vdash M : p \to q$ で終了します。このコンテキストのスパインにはタイプ $p \to q$ がなく、$\bot$ で終わるスパイン タイプがないため、$M$ は中止ではありません。また、$\vee$ がないためケースでもありません。したがって、$M$ は入門であり、$M = \lambda y{:}p.M_1$ は $x : (p \to q) \to p, y : p \vdash M_1 : q$ となります。 $q$ は変数であるため、$M_1$ は入門ではありません。それは脊椎でも、脊椎の中断でもありません。頭部 $x$ および $y$ を持つスパインのタイプは、$(p \to q) \to p$、$p$、および $p$ であり、いずれも $q$ または $\bot$ ではありません。これは矛盾です。
:::

::: lean prop:cuho-peirce
:::

## 決定可能性

::: theorem thm:cuho-inhabitation-decidable (Inhabitation is decidable) {lean="none: the proof that the search stops and is complete needs the subformula property and a long count of the goals"}
$\vee$ のない各式 $A$ では、@alg:cuho-inhabit は停止し、$A$ が存在する場合に限り、$A$ の閉じた項を返します。したがって、直観主義的命題論理における $\vee$ のない式の証明可能性は決定可能です。
:::

::: proof
検索が停止します。ツリー内の各目標 $\Gamma \vdash B$ には $B$ と、$\operatorname{Sub}(A)$ の $\Gamma$ の式があります。これは根幹に当てはまり、ステップ 3 ～ 5 は $B$ の一部と $\Gamma$ の公式の一部からゴールを作成するだけです。ステップ 3 で式が追加され、ステップ 4 と 5 では $\Gamma$ が維持されるため、分岐に沿ってセット $\Gamma$ は増加するだけです。したがって、最大 $s$ 回変更されます。ここで、$s$ は、$\operatorname{Sub}(A)$ 内の式の数です。 $\Gamma$ は同じですが、ブランチ上の目標はステップ 2 によって異なるため、最大でも $s$ になります。したがって、各ブランチには最大でも $s(s + 1)$ ノードがあり、各ノードには有限の数の子があります。したがって、木は有限です。

検索は健全です。各ステップは入力規則に従って目標の用語を返すため、返される用語は $A$ の閉じられた用語になります。

検索が完了しました。ステップ 3 から 5 に従い、ステップ 2 のテストを行わずに各ノードで成功するゴールの * 検索ツリー* をゴールの有限ツリーと呼びます。3 つのことを示します。

(a) $N$ が正常の $\Gamma \vdash N : B$ の場合、ゴール $\Gamma \vdash B$ には検索ツリーがあります。ステップ 5 では変数と $\bot$ に対してのみスパインを作成するため、難易度はスパインである含意または接続詞の通常の用語です。まず主張を示します。 $\Gamma$ の式 $H$ に、引数の Goals に検索ツリーがある $B$ へのパスがある場合、$\Gamma \vdash B$ には検索ツリーがあります。さらに、パスが $\bot$ で終わる場合、各 $C$ も $\Gamma \vdash C$ になります。証明は、$B$ または $C$ の帰納法によって行われます。 $B$ が変数または $\bot$ の場合、ステップ 5 ではパスが使用されます。 $B = D \to D'$ の場合、ステップ 3 により目標は $\Gamma, D \vdash D'$ になります。 $D$ の引数によって拡張されたパスは、$H$ から $D'$ になります。新しい引数のゴール $\Gamma, D \vdash D$ には、$D$ からの空のパスを持つ短い式 $D$ のクレームによる検索ツリーがあります。古い引数のゴールには、各コンテキストに $D$ が追加された同じツリーがあります。 $D'$ のクレームはツリーを与えます。 $B = D \wedge D'$の場合、手順4と$\operatorname{fst}$、$\operatorname{snd}$で延長したパスでも同様に得られ、$C$の場合も同様です。この主張では、(a) の後に、格なしの @lem:cuho-normal-shape の形式を使用した $N$ の帰納法が続きます。

(b) ゴールに探索木がある場合、分岐上でゴールが繰り返されない探索木があります。ゴール $G$ がノード $u$ に現れ、再び $u$ の下のノード $v$ に現れる場合、$u$ のサブツリーの代わりに $v$ にサブツリーを置きます。これは、$u$ の代わりの $G$ の検索木です。これは、検索木は目的のみに依存し、木のノード数が少ないためです。ゴールがなくなるまで繰り返します。

(c) ゴール $G$ に、分岐上でゴールが繰り返されず、リスト $L$ 内にゴールが存在しない検索ツリーがあるとします。次に、その上のリスト $L$ を使用して $G$ を検索すると、用語が返されます。これは木の高さからの帰納法によるものです。ツリーのルートでは、いくつかのサブ目標を持つステップ 3 ～ 5 のケースが使用され、各サブ目標には、$G$ が追加されたリスト $L$ と同じプロパティを持つサブツリーがあります。検索では、ケースをある順序で試行します。ツリーが使用するケースに到達すると、同じリストで同じサブゴールを検索し、帰納仮説により、それらはすべて用語を返します。したがって、検索では、その時点またはそれ以前の用語が返されます。

$A$ が居住している場合、@thm:cuho-normalization による通常の終了タームがあり、ゴール $\vdash A$ には (a) による検索ツリーがあり、(b) による反復ゴールのない検索ツリーがあります。 (c) 空のリストを使用すると、検索により用語が返されます。
:::

ブランチは短いですが、ツリーは広くなる可能性があります。ノードは、それぞれ独自のサブツリーを持つ多くの変数とパスを試すことができ、検索時間は $A$ と指数関数的に増加する可能性があります。スタットマンは、複雑性理論のよく知られた未解決の問題に予期せぬ答えがない限り、これより優れた方法はないことを証明しました。

::: theorem thm:cuho-statman (Statman) {lean="none: the proof of PSPACE-hardness needs a reduction from quantified Boolean formulas and a model of PSPACE, which Mathlib does not have"}
$\to$ のみを使用した単純に型付けされた λ 計算のインハビテーション問題、つまり直観主義的命題論理の含意フラグメントの証明可能性問題は、PSPACE 完全 [@statman1979] です。
:::

PSPACE は、入力サイズの多項式によって制限されるメモリ量を使用してマシンが決定できる問題のクラスです。 @alg:cuho-inhabit の検索は、最大 $s(s + 1)$ ゴールの現在のブランチのみを保持し、検索時に各サブツリーを忘れる場合、このクラスに含まれます。下限は証明しません。 @exr:cuho-statman1979 は、より単純な削減を行います。

::: check chk:cuho-inhabitation
1. $(p \to q \to r) \to q \to p \to r$ で手動で検索を実行し、用語を入力します。
2. どの式が $p \wedge (q \to r)$ のパスを終了しますか?また、各パスはどの引数を要求しますか?
3. パースの法則のツリーで目標 $(p \to q) \to p, p \vdash q$ が失敗するのはなぜですか?
:::
