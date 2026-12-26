---
title: 弱い正規化
---

このセクションでは、入力されたすべての用語が正規形であることを証明します。証明は、各 redex に次数、その関数の型のサイズを与え、最大次数の redex を契約します。ステップではリデックスをコピーして新しいリデックスを作成できますが、作成されるリデックスの次数が小さいことが証明されています。このセクションは正規化の代償で終わります。ステップ数は指数関数の塔になる可能性があります。

このセクションと次のセクションの用語は、矢印が唯一の型である教会スタイルの用語であり、コンテキスト $\Gamma$ で入力されます。 @thm:stlc-subject-reduction により、型付き項のすべての reduct は同じ型で型付けされるため、すべての reduct のすべての部分項にも型があります。

## 学位

::: definition def:stlc-degree (学位)
タイプ $A$ の次数 $\delta(A)$ は、ツリーとしての高さです。原子の場合は $\delta(A) = 1$、$\delta(A \to B) = 1 + \max(\delta(A), \delta(B))$ になります。 redex $(\lambda x{:}A.P) Q$ の次数は、その関数 $\lambda x{:}A.P$ のタイプ $A \to B$ の次数 $\delta(A \to B)$ です。用語の次数はそのリデックスの最大次数であり、リデックスがない場合は $0$ になります。
:::

::: lean def:stlc-degree
:::

つまり、$\delta(o \to o) = 2$ と $\delta((o \to o) \to o \to o) = 3$、そしてすべての redex には少なくとも $2$ の学位があります。タイプ $(A \to A) \to A \to A$ の場合は $N_A$、$N_o$ の場合は $N$、タイプ $N_A$ のタイプ $A$ の教会数字 $2$ の場合は $2_A = \lambda f{:}A \to A.\lambda x{:}A.f(f x)$ と書き込みます。 $2_{o \to o}\,2_o$ という用語は、タイプ $N_{o \to o}$ の「2 回適用」機能を $N$ の同じ機能に適用します。その関数のタイプは $N_{o \to o} = ((o \to o) \to o \to o) \to (o \to o) \to o \to o$、次数 $4$ であるため、その 1 つの redex の次数は $4$ です。

証明では、ステップ後の用語の冗長表現がどこから来たのかを知る必要があります。 $M \to_\beta M'$ が Redex $R = (\lambda x{:}A.P) Q$ を契約するとします。ここで、$P$ のタイプは $B$ です。 $M'$のリデックスは、$R'$となると、$M$のリデックス$R'$の残差であり、5つのケースがあります。 Redex $R$ 自体には残留物はありません。 $R'$ が $R$ の外側にある場合、同じ場所に 1 つの残差があります。 $R'$ に $R$ が含まれる場合、同じ場所に 1 つの残差があり、$R$ の代わりに $R$ の契約が含まれます。 $R'$ が $P$ 内にある場合、$P[x := Q]$ には 1 つの残差があり、その中に $x$ に $Q$ が代入されます。 $R'$ が $Q$ 内にある場合、$Q$ の各コピーに 1 つの残差があり、$P$ 内の $x$ の空き出現ごとに 1 つずつ残差が存在するため、存在しない可能性もあれば、多く存在する可能性もあります。残差は、それが由来する redex と同じ次数を持ちます。その理由は、$A$ 型の項を $A$ 型の変数に置き換えても、部分項 (@prop:stlc-substitution) の型が変更されないためです。

::: lemma lem:stlc-created (Created redexes) {lean="none: the proof needs the residuals of redexes, which are not yet defined in Lean"}
$M \to_\beta M'$ を次数 $\delta(A \to B)$ の Redex $R = (\lambda x{:}A.P) Q$ と契約させます。 $M$ のレデックスの残差ではない $M'$ のすべてのレデックスは、次数 $\delta(A)$ または $\delta(B)$ を持っているため、その次数は $R$ の次数よりも小さくなります。
:::

::: proof
$M'$ のリデックスは、機能が $\lambda$ であるアプリケーションです。ステップは$R$のみ$M$に変化します。したがって、残差ではない $M'$ の redex は、$M$ では redex ではなかったアプリケーションが redex になったものです。その機能またはアプリケーション自体は、契約書 $P[x := Q]$ が置かれた場所、または $Q$ のコピーが置かれた場所です。方法は 3 つあります。

1. $R$ は $M$ 内のアプリケーション $R\,Q'$ の機能であり、$P$ は抽象化 $\lambda y{:}B_1.P'$ です。次に、$R\,Q'$ は Redex $(\lambda y{:}B_1.P'[x := Q])\,Q'$ になり、その関数のタイプは $P$ の $B$ になります。
2. $R$ は、$M$、$P = x$、$Q$ のアプリケーション $R\,Q'$ の機能であり、抽象化です。次に、$R\,Q'$ は $Q\,Q'$ になり、その関数 $Q$ の型は $A$ になります。
3. $P$ にはサブターム $x\,P'$ があり、$Q$ は抽象化です。次に、この $x$ の $Q$ のコピーは redex $Q\,P'[x := Q]$ の機能であり、$Q$ のタイプは $A$ です。

最初のケースでは、新しい Redex の次数は $\delta(B)$ で、他の 2 つのケースでは $\delta(A)$ です。どちらも$\delta(A \to B) = 1 + \max(\delta(A), \delta(B))$より小さいです。
:::

## 証拠

チューリングはこの証明をメモに書きましたが、公開しませんでした。ガンディはそれを 1980 年 [@gandy1980turing] に公開しました。それぞれのステップを慎重に選択します。

::: theorem thm:stlc-weak-normalization (弱い正規化)
単純に型付けされた λ 計算の各項は正規形を持ちます。最も大きな次数のリデックスのうち、最も右から始まるものがそれに到達するという戦略です。
:::

::: proof
$M$ を入力済みの用語とします。各用語にペア $(d, n)$ を割り当てます。ここで、$d$ はその次数、$n$ は次数 $d$ のリデックスの数です。通常の用語には $(0, 0)$ のペアがあります。 $M$ に $(d, n)$ と $d > 0$ のペアがあり、$R = (\lambda x{:}A.P) Q$ が最も右から始まる次数 $d$ の Redex であるとします。 $R$、$P$、または $Q$ 内のすべての Redex は、$R$ の先頭の右側から始まるため、次数は $d$ より小さくなります。 $R$ を契約し、新しい用語 $M'$ の次数 $d$ のリデックスを確認します。 @lem:stlc-created とは、消滅した $R$ 以外の、$M$ における $d$ 度のリデックスの残存です。これらはいずれも $Q$ 内にないため、それぞれに残差が 1 つだけあります。したがって、$M'$ には、$d$ 度の $n - 1$ redex があり、それより大きな度数の redex はありません。 $n > 1$ の場合は $(d, n - 1)$、$n = 1$ の場合は $(d', n')$ と $d' < d$ のペアです。

したがって、ペアは各ステップで辞書編集順に下がります。この順序で厳密に減少する自然数のペアの無限のシーケンスは存在しません。最初のエントリは有限の頻度でのみ減少し、最初のエントリが 2 回減少する間に、2 番目のエントリは各ステップで減少します。したがって、戦略は、有限のステップを経た後、$M$ の通常の形式である $(0, 0)$ ペアの項で停止します。
:::

::: lean thm:stlc-weak-normalization
:::

Redex の選択は重要です。 $Q$ 内の次数 $d$ のリデックスは、$P$ 内の $x$ が出現するたびに 1 回ステップによってコピーされ、カウント $n$ が増加する可能性があります。最大次数の右端の Redex を選択するとこれが回避され、この戦略の 1 つのステップで最大次数の 1 つの Redex が削除され、その次数はまったく作成されないことが証明されています。証明によりアルゴリズムが得られます。

::: algorithm alg:stlc-normalize (Normalization by degrees) {lean="none: the algorithm needs the degree of each redex and the trace of the pairs, which are not yet defined in Lean"}
入力: コンテキスト $\Gamma$ に入力された、唯一のタイプフォーマーとして矢印を持つ用語 $M$。出力: $M$ の通常形式と、ペア $(d, n)$ のトレース。

1. $M$ のリデックスを、最初のシンボルの位置ごとに左から右に、関数の型から計算された次数とともにリストします。
2. 何もない場合は停止: $M$ が正常です。
3. $d$ を最大次数とし、$n$ を次数 $d$ のリデックス数とします。 $(d, n)$を印刷します。
4. リスト内の次数 $d$ の最後の redex を短縮し、新しい用語でステップ 1 に進みます。
:::

`Redexes` は、リデックスとそのパスおよび度合いをリストします。パスは第 1 章の表記にあります。$\lambda$ の本体の場合は `b`、関数の場合は `f`、アプリケーションの引数の場合は `a` です。 `Pick` は最大次数の最後の 1 つを取り、`WeakNormalize` が繰り返されます。

```go file=examples/F7/stlc/normalize.go region=stlc-weak
// Pick chooses the redex that the proof of weak normalization contracts: of
// the redexes of the largest degree, the one that starts furthest to the
// right. No redex of that degree lies inside it.
func Pick(rs []Redex) (Redex, bool) {
    d, _ := Measure(rs)
    for k := len(rs) - 1; k >= 0; k-- {
        if rs[k].Degree == d {
            return rs[k], true
        }
    }
    return Redex{}, false
}

// Step is one line of a trace of WeakNormalize.
type Step struct {
    Term     *Tm
    D, N     int   // the measure of Term
    Contract Redex // the redex contracted next, if Term is not normal
}

// WeakNormalize contracts the redex that Pick chooses until the term is
// normal or limit steps are done.
func WeakNormalize(g Context, m *Tm, limit int) ([]Step, bool) {
    var steps []Step
    for k := 0; ; k++ {
        rs := Redexes(g, m)
        d, n := Measure(rs)
        r, ok := Pick(rs)
        steps = append(steps, Step{Term: m, D: d, N: n, Contract: r})
        if !ok {
            return steps, true
        }
        if k == limit {
            return steps, false
        }
        m = Contract(m, r.Path)
    }
}

```

## 痕跡

このセクションの冒頭の $2_{o \to o}\,2_o$ という用語を、その 1 つのリデックスが $4$ であるとします。 `ExampleWeakNormalize` は、ステップ、$(d, n)$ のペア、次に短縮された Redex、およびそのタイプが消去された用語を含むトレースを出力します。次に、正常な形式に達したことを示す `true` という行が出力されます。残りの出力は次の見出しの下に表示されます。

```text
0   (4,1)  contract degree 4 at ""  (λf.λx.f(fx))(λf.λx.f(fx))
1   (3,2)  contract degree 3 at "ba"  λx.(λf.λx.f(fx))((λf.λx.f(fx))x)
2   (3,1)  contract degree 3 at "b"  λx.(λf.λx.f(fx))(λx'.x(xx'))
3   (2,2)  contract degree 2 at "bba"  λx.λx'.(λx'.x(xx'))((λx'.x(xx'))x')
4   (2,1)  contract degree 2 at "bb"  λx.λx'.(λx'.x(xx'))(x(xx'))
5   (0,0)  normal  λx.λx'.x(x(x(xx')))
```

最初のステップでは、@lem:stlc-created のケース 3 により、次数 $4$ のリデックスを縮小し、次数 $3$ の 2 つのリデックスを作成します。本体 $f(f x)$ には、関数の場所に $f$ が 2 回出現し、引数は抽象化されています。ステップ 1 の用語では、両方の redex は、タイプ $N$、次数 $3$ の関数 $2_o$ を持っています。 `ba` の redex は `b` の redex の右側から始まり、その引数の内側にあり、戦略は最初にそれを縮小します。 `b` のものを最初に契約すると、`ba` のものを 2 回コピーします。 @fig:stlc-degrees は、ステップ 1 の項をツリーとして表示します。ペアは $(4,1)$、$(3,2)$、$(3,1)$、$(2,2)$、$(2,1)$、$(0,0)$ と各ステップで下に進み、標準形式は $\lambda x.\lambda x'.x(x(x(x x')))$、最初の境界変数として $x$ を持つ数値 $4$ です。

::: figure fig:stlc-degrees {fig=f7-stlc-degrees width=1.0}
トレースのステップ 1 の用語 $\lambda x.2_o\,(2_o\,x)$ をツリーとして表示します。 2 つのリデックスは、パス `b` および `ba` で、その次数 $3$ でマークされています。この戦略は、`ba` で redex を収縮します。これは、最も右から始まる最大の次数の 1 つで、もう 1 つの引数の内側にあります。
:::

コマンド `go run ./F7/stlc/cmd/stlc -weak '(λf:N.λx:o->o.f(fx))(λf:o->o.λx:o.f(fx))'` は、このトレースを出力します。パーサーは、`N` を $N_o = (o\to o)\to o\to o$ として読み取ります。これは、$A = o\to o$ の $A\to A$ でもあるため、最初の抽象化は $2_{o\to o}$ になります。

## 正規化の長さ

証明にはステップ数の制限があり、その制限は大きいです。ステップは、$(\lambda x.P) Q$ を $P[x := Q]$ に置き換えます。これにより、$x$ の最大 $|P|$ 回の出現ごとに $Q$ のコピーが配置されるため、サイズの項 $s \ge 2$ は、最大で $s^2$ のサイズの項になります。戦略のラウンドでは、次数が $d$ に留まるステップは、ステップごとにカウント $n$ が 1 ずつ減ります。したがって、サイズ $s$ で開始されるラウンドには、最大 $s$ のステップがあり、最大 $s^{2^s} \le 2^{2^{2s}}$ のサイズで終了します。すべての Redex には少なくとも $2$ の次数があるため、次数の項 $d$ は最大でも $d - 1$ ラウンドを必要とします。したがって、ステップ数は最大でも $d - 1$ サイズの合計であり、各ステップは以前の 2 倍の指数関数です。つまり、指数関数の塔の高さが $d$ に応じて増加します。

いくつかの点では、これほど優れた戦略はありません。 $k$ の 2 つのタワーを $2 \uparrow\uparrow 0 = 1$ と $2 \uparrow\uparrow (k + 1) = 2^{2 \uparrow\uparrow k}$ で表す場合は、$2 \uparrow\uparrow k$ と書きます。 $T_k$ という用語は、$2\,2 \cdots 2$ であり、$k$ の数字があり、左側にアプリケーションが関連付けられており、それぞれのアプリケーションが次のアプリケーションに適合するタイプになっています。最後の数字は $2_o$ で、もう 1 つは $2_A$ です。ここで、$A \to A$ はその後の数字の種類です。この場合、$T_k$ はタイプ $N$、サイズ $8k - 1$ を持ち、第 1 章の計算 ($\overline{m}\,\overline{n}$ が $\overline{n^m}$ になる) により、その標準形式は $2 \cdot (2 \uparrow\uparrow k) + 3$ ノードを持つ数値 $2 \uparrow\uparrow k$ になります。各ステップのサイズは最大でも 2 乗であるため、$t$ ステップのサイズは最大でも $(8k)^{2^t}$ に達するため、すべての戦略で
$$ t \ge 2 \uparrow\uparrow (k - 2) - \log_2 \log_2 (8k) $$ {#eq:stlc-タワー下}
正常なフォームに到達するためのステップ。パッケージの関数 `Twos` は $T_k$ をビルドします。

`ExampleWeakNormalize` は、@alg:stlc-normalize のストラテジーと、$T_1$、$T_2$、$T_3$ の通常の順序を実行します。タイプ、サイズ、次数、それぞれのステップ、標準形式のサイズ、およびそれが数字である数を出力します。

```text
1 (o → o) → o → o 7 0 0 true 0 true 7 2
2 (o → o) → o → o 15 4 5 true 6 true 11 4
3 (o → o) → o → o 23 5 24 true 42 true 35 16
```

$T_k$ の次数は、$k \ge 2$ の $k + 2$ です。証明の戦略は、$T_2$ および $T_3$ で $5$ および $24$ ステップを実行し、通常の順序は $6$ および $42$ を実行します。 $T_4$ という用語は、$131075$ ノードの標準形式 $\overline{65536}$ を持ち、プログラムはメモリ内でこれに到達しません。 $T_5$ の通常の形式は、$2^{65536}$ の数値、つまり $19729$ の 10 進数を含む数値です。 @fig:stlc-tower は成長をプロットします。

::: figure fig:stlc-tower {fig=f7-stlc-tower width=0.9}
$T_k = 2\,2 \cdots 2$ という用語と $k$ の数字、$k = 1, \dots, 5$。バーは、$2 \uparrow\uparrow k$ の小数桁数、つまり $T_k$ を対数スケールで縮小した数値 $1, 1, 2, 5, 19729$ を示します。この用語は、ある $k$ から次の $8$ ノードまで増加します。ラベルは、証明の戦略のステップと、プログラムが計算した正規の順序を示します。
:::

したがって、正規化は成り立ちますが、それは計算コストの指針にはなりません。用語 $T_6$ には $47$ 個のノードがあり、その正規形である数字 $2 \uparrow\uparrow 6 = 2^{2^{65536}}$ には、観測可能な宇宙の原子の数 (約 $10^{80}$) よりも多くのノードがあります。 @eq:stlc-tower-lower の境界は正規形のサイズのみを使用するため、あらゆる戦略に当てはまり、@sec:stlc-tait の強力な正規化にも当てはまります。

::: check chk:stlc-weak
1. $o \to o \to o$、$(o \to o) \to o$、$N_{o \to o}$ タイプの次数を計算します。
2. $(\lambda x{:}o \to o.x\,y)(\lambda z{:}o.z)$ という用語では、コンテキストに $y : o$ が含まれていますが、そのステップではどの redex が作成され、@lem:stlc-created のどのケースによって作成されますか?その程度は何ですか?
3. @thm:stlc-weak-normalization の証明では、最大次数の左端の redex が選択されないのはなぜですか?
:::
