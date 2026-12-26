---
title: モデルという用語
---

3 番目のステップでは、理論に基づいて構造を構築します。構造には要素が必要ですが、理論には記号しか与えられません。ヘンキンのアイデアは、閉じた用語そのものを要素として使用することです。理論がそれらが等しいと証明した場合、2 つの閉じた項は同じ要素を与える必要があるため、宇宙は閉じた項のクラスのセットです。

## クローズドタームの証明可能な平等性

このセクションの $T$ は、少なくとも 1 つの定数記号を含む言語 $\mathcal{L}'$ の理論であり、閉じた項が存在します。 $\mathcal{L}'$ の終了条件のセットについては、$C$ と書き込みます。閉じた項 $t$ と構造体 $\mathfrak{A}$ の場合、$t$ には変数がないため、値 $t^{\mathfrak{A}}[s]$ は代入 $s$ に依存しません。そのため、$t^{\mathfrak{A}}$ と書きます。

::: definition def:henk-closed-term (クローズドタームの証明可能な平等性)
クローズドターム $t$ および $u$ の $\mathcal{L}'$ の場合、$T \vdash t = u$ の場合は $t \sim_T u$ とします。
:::

::: lean def:henk-closed-term
:::

::: proposition prop:henk-congruence (証明可能な等価性は合同です)
1. 関係ＺＸＱ０ＱＸＺは、ＺＸＱ１ＱＸＺ（ＺＸＱ２ＱＸＺ）上の同値関係である。
2. $f$ を $n$ 項関数シンボルとし、$i = 1, \dots, n$ を $t_i \sim_T u_i$ とします。続いて$f(t_1, \dots, t_n) \sim_T f(u_1, \dots, u_n)$。
3. $R$ を $n$ 項の関係記号とし、$i = 1, \dots, n$ を $t_i \sim_T u_i$ とします。次に、$T \vdash R(u_1, \dots, u_n)$ の場合に限り、$T \vdash R(t_1, \dots, t_n)$ になります。
:::

::: proof
1. 反射性は ${=}\mathrm{I}$ のルールです。対称性と推移性は @prop:fnd-equality-derived の一部です。$T$ からの $t = u$ と $u = v$ の導出から、$T$ からの $u = t$ と $t = v$ の導出が得られます。
2. 3. これらは、@prop:fnd-equality-derived の合同部分であり、$T$ からの $t_i = u_i$ の導出 $n$ に適用されます。パート 3 では、逆方向に対称性が使用されます。
:::

::: lean prop:henk-congruence
:::

パート 2 と 3 との関係は *合同* です。関数と関係の記号が尊重されます。これらの部分により、クラスに選択した名前から独立した次の定義が作成されます。

::: definition def:henk-term-model (期間モデル)
$T$ の **期間モデル** は、次の部品を含む構造 $\mathfrak{A}_T$ です。 $\sim_T$ の下の $t$ のクラスに $[t]$ を書き込みます。

1. 宇宙は商集合 $C / {\sim_T}$ (@def:quotient-set) です。
2. 定数シンボル $c$、$c^{\mathfrak{A}_T} = [c]$ の場合。
3. $n$ 項関数シンボル $f$、$f^{\mathfrak{A}_T}([t_1], \dots, [t_n]) = [f(t_1, \dots, t_n)]$ の場合。
4. $n$ 項関係記号 $R$ の場合、$T \vdash R(t_1, \dots, t_n)$ の場合に限り、$([t_1], \dots, [t_n]) \in R^{\mathfrak{A}_T}$。
:::

::: lean def:henk-term-model
:::

::: proposition prop:henk-well-defined (モデルという用語は明確に定義されています)
1. @def:henk-term-model のパート 3 と 4 は、クラス $[t_i]$ で選択した項 $t_i$ に依存しません。
2. 各クローズドターム $t$、$t^{\mathfrak{A}_T} = [t]$。
3. クローズドターム $t$ および $u$、$T \vdash t = u$ の場合に限り、$\mathfrak{A}_T \models t = u$。 $n$ 項関係記号 $R$ および閉項 $t_1, \dots, t_n$、$\mathfrak{A}_T \models R(t_1, \dots, t_n)$ の場合は、$T \vdash R(t_1, \dots, t_n)$ の場合に限ります。
:::

::: proof
1. 各 $i$、つまり $t_i \sim_T u_i$ を $[t_i] = [u_i]$ とします。 @prop:henk-congruence のパート 2 は $[f(t_1, \dots, t_n)] = [f(u_1, \dots, u_n)]$ を与え、パート 3 はパート 4 の条件が変わらないことを示しています。
2. $t$ の誘導により。定数シンボルの場合、定義により $c^{\mathfrak{A}_T} = [c]$。 $t = f(t_1, \dots, t_n)$ の場合、帰納法の仮説と定義のパート 3 により、値は $f^{\mathfrak{A}_T}(t_1^{\mathfrak{A}_T}, \dots, t_n^{\mathfrak{A}_T}) = f^{\mathfrak{A}_T}([t_1], \dots, [t_n]) = [f(t_1, \dots, t_n)]$ になります。
3. パート 2 では、$[t] = [u]$、つまり $T \vdash t = u$ の場合に限り、$\mathfrak{A}_T \models t = u$ となります。そして、パート 2 (条件 $T \vdash R(t_1, \dots, t_n)$) により、$([t_1], \dots, [t_n]) \in R^{\mathfrak{A}_T}$ の場合に限り、$\mathfrak{A}_T \models R(t_1, \dots, t_n)$ となります。
:::

::: lean prop:henk-well-defined
:::

したがって、用語モデルは、$T$ がそれを導出したときに、アトミック文を正確に真にします。他の文では、これは一般に失敗します。 $T = \{P(c) \vee Q(c)\}$ 理論は $P(c)$ も $Q(c)$ も導出しません。そのため、$\mathfrak{A}_T$ ではどちらも偽であり、$\mathfrak{A}_T$ は $T$ のモデルではありません。次のセクションの真理補題は、最大一貫性のあるヘンキン理論の項モデルにはそのような欠陥がないことを示しています。項モデルの各要素は、閉じられた項の値です。 @exr:henk-numerals では、言語 $\{0, S\}$ の空理論の用語モデルは $\mathbb{N}$ のコピーです。

## 例

::: example ex:henk-term-model (サイクルのある期間モデル)
定数記号 $c$ と単項関数記号 $f$ を持つ $\mathcal{L}' = \{c, f\}$ とし、$f$ のコピー $n$ を持つ項の $f^n(c)$ を書きます。 $T = \{f^4(c) = f(c)\}$にしましょう。 @prop:henk-congruence のパート 2 により、$f$ を両側 $n$ 回適用すると、各 $n$ に対して $T \vdash f^{n + 4}(c) = f^{n + 1}(c)$ が得られます。推移性により、$m, m' \geq 1$ および $m - m'$ が $3$ で割り切れる場合は常に $f^m(c) \sim_T f^{m'}(c)$ となります。したがって、$\mathfrak{A}_T$ には、最大 4 つの要素 $[c]$、$[f(c)]$、$[f^2(c)]$、および $[f^3(c)]$ が含まれます。

これら 4 つのクラスは異なります。 $\mathfrak{B}$ にユニバース $\{0, 1, 2, 3\}$ を持たせ、$c^{\mathfrak{B}} = 0$ と $f^{\mathfrak{B}}$ は $0 \mapsto 1$、$1 \mapsto 2$、$2 \mapsto 3$、$3 \mapsto 1$ によって与えられます。次に $(f^4(c))^{\mathfrak{B}} = 1 = (f(c))^{\mathfrak{B}}$ ですので、$\mathfrak{B}$ は $T$ のモデルになります。 $c$、$f(c)$、$f^2(c)$、および $f^3(c)$ という用語には、$\mathfrak{B}$ の 4 つの異なる値 $0$、$1$、$2$、および $3$ があります。 $i, j \leq 3$ を含む一部の $i \neq j$ に対する $T \vdash f^i(c) = f^j(c)$ の場合、健全性は $\mathfrak{B} \models f^i(c) = f^j(c)$ になりますが、これは誤りです。したがって、$\mathfrak{A}_T$ には 4 つの要素があります。 $f^{\mathfrak{A}_T}$ は、$[c]$ を長さ $3$ のサイクルに送信し、$\mathfrak{B}$ と同型です。 @prop:henk-well-definedのパート3で$T$のモデルです。 @fig:henk-quotient はクラスを示します。
:::

::: figure fig:henk-quotient {fig=f2-henk-quotient width=0.9}
$\{f^4(c) = f(c)\}$の期モデル。左: 線上の閉じた用語 $c, f(c), f^2(c), \dots$ 。それぞれが $f$ によって次の用語に結合されます。この方程式は、$f^4(c)$ を $f(c)$ に結合し、合同により各 $f^{n + 4}(c)$ を $f^{n + 1}(c)$ に結合します。右: 4 つのクラス (矢印は $f^{\mathfrak{A}_T}$)。クラス $[c]$ は、長さ $3$ のサイクルにつながります。
:::

この例では、健全性を使用して、2 つの項が等しくないことが証明されました。閉じた方程式の有限集合の場合、これはプログラムによって実行できます。そのプログラムを次に示します。

## 合同閉包

$E$ を有限言語の閉じた方程式の有限集合とする。 $E$ はどの閉じた方程式を導き出しますか?数値 $d$ を固定し、$S$ を最大 $d$ の深さの閉じた項のセットとする。ここで、定数シンボルの深さは $0$ であり、$f(t_1, \dots, t_n)$ の深さは $t_i$ の最大深さより 1 つ大きくなります。集合 $S$ は有限であり、その各項の各下位項が含まれています。少なくとも $E$ の各用語の深さを $d$ として取得し、これらの用語が $S$ に含まれるようにします。このアルゴリズムは、$S$ 上の $\sim_E$ のクラスを計算します。$S$ の 2 つの項は、$E$ が方程式を導出したときに正確に 1 つのクラスになります。

::: algorithm alg:henk-congruence-closure (合同閉包)
入力: 閉じた方程式の有限セット $E$ と、最大 $d$ の深さの閉じた項のセット $S$ ($S$ 内の $E$ の各項を含む)。出力: $S$ のパーティション。

1. 独自のクラスの $S$ の各項から開始します
2. $E$ の各方程式 $t = u$: $t$ と $u$ のクラスをマージします。
3. 繰り返します。$i$ ごとに 1 つのクラス内の $S$ の 2 つの項 $f(t_1, \dots, t_n)$ および $f(u_1, \dots, u_n)$ と $t_i$ および $u_i$ について、それらのクラスをマージします。パスが何も結合しないときに停止する
4. クラスを返す
:::

クラスは、union-find 構造内に保持されます。各クラスは用語のツリーであり、$S$ 内の位置に応じて番号が付けられ、ツリーのルートがクラスに名前を付けます。 `Find` は親をルートまでたどってから、ルートのパス上の各項をポイントするため、後の呼び出しは短くなります。 `Union` は 2 つのツリーを結合します。

```go file=examples/F2/termmodel/termmodel.go region=uf
// A UF is a union-find structure on the numbers 0 to n-1. Each class is a tree, parent[i] is the parent of i, and
// the root of the tree is the representative of the class.
type UF struct{ parent []int }

func NewUF(n int) *UF {
    u := &UF{parent: make([]int, n)}
    for i := range u.parent {
        u.parent[i] = i
    }
    return u
}

// Find returns the representative of the class of i, and then points each number on the path from i at it.
func (u *UF) Find(i int) int {
    r := i
    for u.parent[r] != r {
        r = u.parent[r]
    }
    for u.parent[i] != r {
        u.parent[i], i = r, u.parent[i]
    }
    return r
}

// Union merges the classes of i and j, with the smaller representative as the new one, and reports whether the
// classes were different.
func (u *UF) Union(i, j int) bool {
    a, b := u.Find(i), u.Find(j)
    if a == b {
        return false
    }
    u.parent[max(a, b)] = min(a, b)
    return true
}
```

ステップ 3 では、用語のすべてのペアが比較されるわけではありません。各用語 $f(t_1, \dots, t_n)$ に対して、署名 (シンボル $f$ と $t_i$ のクラスのルート) が形成されます。同じ署名を持つ 2 つの用語をマージする必要があり、テーブルで各署名を持つ最初の用語が検索されます。

```go file=examples/F2/termmodel/termmodel.go region=closure
for _, e := range eqs {
    uf.Union(index[e[0].String()], index[e[1].String()])
}
for changed := true; changed; {
    changed = false
    // sig maps a function symbol with the classes of the arguments to the first term with them
    sig := make(map[string]int)
    for i, t := range terms {
        if len(t.Args) == 0 {
            continue
        }
        key := t.Fun
        for _, a := range t.Args {
            key += " " + strconv.Itoa(uf.Find(index[a.String()]))
        }
        if j, ok := sig[key]; !ok {
            sig[key] = i
        } else if uf.Union(i, j) {
            changed = true
        }
    }
}
```

マージごとにクラスの数が 1 つ減るため、マージの数は $|S|$ よりも少なくなり、最大 $|S|$ 回のパス後にループが停止します。最後のパスではマージは行われないため、その間にルートは変更されません。この場合、同じ署名を持つ 2 つの項は ​​1 つのクラスに属します。

::: proposition prop:henk-closure-correct (合同閉包は正しい)
$S$ の用語 $t$ および $u$ については、$E \vdash t = u$ の場合に限り、@alg:henk-congruence-closure は $t$ と $u$ を 1 つのクラスに置きます。
:::

::: proof
出力が $t$ と $u$ を 1 つのクラスに置く場合は、$t \approx u$ と書き込みます。

$t \approx u$の場合は$E \vdash t = u$。ステップ 2 の各マージは、$E \vdash t = u$ を使用して 2 つの項を結合します。ステップ 3 の各マージでは、引数が 1 つのクラスにある 2 つの項が結合されます。これらの引数が等しいことが証明された場合、@prop:henk-congruence のパート 2 により、2 つの項も等しいことになります。 1 つのクラスの 2 つの項はマージの連鎖によって結合され、推移性はマージの数に関する帰納法によって要求を与えます。

$E \vdash t = u$の場合は$t \approx u$。 $t$ と $u$ が $\approx$ のクラスである値 $[t]$ と $[u]$ を持つ、$E$ のモデル $\mathfrak{B}$ を構築します。そのユニバースは、$\approx$ のクラスのセットと、もう 1 つの要素 $\star$ を組み合わせたものです。 $c^{\mathfrak{B}} = [c]$にしましょう。 $S$ のいずれかの項 $f(t_1, \dots, t_n)$ が $i$ ごとに $[t_i] = x_i$ を持つ場合は $f^{\mathfrak{B}}(x_1, \dots, x_n) = [f(t_1, \dots, t_n)]$ とし、そうでない場合は $\star$ とします。ステップ 3 の最後のパスでそのようなすべての項が 1 つのクラスに入れられるため、これは項には依存しません。各関係を空にします。 $v$ の部分項は $S$ にあるため、$v$ の帰納法により、$S$、$v^{\mathfrak{B}} = [v]$ の各項 $v$ について。 $E$ の各方程式 $t' = u'$ はステップ 2 により $t' \approx u'$ となるため、$\mathfrak{B} \models E$ となります。 $E \vdash t = u$なら健全性で$\mathfrak{B} \models t = u$なので$[t] = [u]$。
:::

したがって、出力のクラスは、$S$ に制限された $\sim_E$ のクラスであり、最大 $d$ の深さの項である項モデル $\mathfrak{A}_E$ の部分に名前を与えます。構造 $\mathfrak{B}$ は、$E$ が導き出さない各方程式を反論する $E$ のモデルです。パッケージの関数 `Structure` によってビルドされ、テストによって $E$ のモデルであることが確認されます。 $E = \{f^n(c) = c\}$ および $d = 3n$ の場合、テストでは、$i$ モジュロ $n$ を使用した $f^i(c)$ の $n$ クラスが確認されます。 $E = \{f^2(c) = c, f^3(c) = c\}$ の場合、$f(c) = f^3(c) = f(f^2(c))$ と $f^2(c) = c$ は $f(c) = c$ を与えるため、1 つのクラスが見つかります。

::: check chk:henk-term-model
1. @ex:henk-term-model で、$f^{10}(c)$ が含まれるクラスはどれですか?
2. $f$ 単項の言語 $\{c, d, f\}$ の $T = \{c = d\}$ とします。 $\mathfrak{A}_T$ には要素がいくつありますか?授業をしてください。
3. @prop:henk-closure-correct の証明に、要素 $\star$ が必要なのはなぜですか? $v \in S$ および $f(v) \notin S$ を含む用語 $f(v)$ を検索します。
:::
