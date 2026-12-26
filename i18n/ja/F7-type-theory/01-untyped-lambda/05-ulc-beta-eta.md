---
title: βとη
---

このセクションでは計算のステップを定義します。ステップ β では、関数をその引数に適用します。ステップ η は、何も追加しない $\lambda$ を削除します。どのステップも適用されない用語は正規形であり、セクションは正規形を持たない用語で終わります。

## 削減

β-redex は用語 $(\lambda x.M) N$ であり、その契約は $M[x := N]$ です。ステップは、期間内の任意の場所で 1 つの Redex を契約します。

::: definition def:ulc-beta-eta (β還元とη還元)
1. 関係 $\to_\beta$ は、すべての $x$、$M$、および $N$ について、$(\lambda x.M) N \to_\beta M[x := N]$ との条件が最も小さい関係であり、3 つのルール ($M \to_\beta M'$ の場合、$M N \to_\beta M' N$、$N M \to_\beta N M'$、および $\lambda x.M \to_\beta \lambda x.M'$) の下で閉じられます。ステップ $M \to_\beta M'$ はβステップです。
2. $n \ge 0$ を持つシーケンス $M = M_0 \to_\beta M_1 \to_\beta \dots \to_\beta M_n = N$ がある場合は $M \twoheadrightarrow_\beta N$。これは、ゼロ以上のステップでの β 還元です。関係 $=_\beta$ は、$\to_\beta$ を含む最小の [[同値関係|同値関係]] です。
3. **η-reduction** は、$x \notin \operatorname{FV}(M)$ の手順 $\lambda x.M x \to_\eta M$ から同じ方法で定義された関係 $\to_\eta$ です。いずれかの種類のステップの場合は $\to_{\beta\eta}$ と書き、0 個以上のステップの場合は $\twoheadrightarrow_\eta$ および $\twoheadrightarrow_{\beta\eta}$ と書きます。
4. **βη変換**は、$\to_{\beta\eta}$を含む最小同値関係$=_{\beta\eta}$です。

β-redex のない用語は、β-normal 形式、または略してnormal form になります。これはルール β の F4 の [[normal-form|normal form]] です。 $M \twoheadrightarrow_\beta N$ を伴う正規形の $N$ という用語は、$M$ の正規形です。
:::

::: lean def:ulc-beta-eta
:::

$M \to_\beta N$ の場合、$N$ は $M$ の 1 ステップ削減であり、$M \twoheadrightarrow_\beta N$ の場合、$N$ は $M$ の削減です。

ルール η は、関数がその値によって固定されることを示しています。$\lambda x.M x$ は、$M$ と同様に、各 $N$ を $M N$ に送信します。条件 $x \notin \operatorname{FV}(M)$ が重要です。$M$ は $x$ になり、$\lambda x$ を削除するとバインドされた $x$ が解放されるため、$\lambda x.x x$ は η-redex ではありません。インデックスでは、η-redex は $\lambda.M\,0$ で、インデックス $0$ は $M$ 内で自由ではなく、その契約は $\mathrm{shift}^{-1}_0(M)$ です。 Lean (@def:typ-definitional-equality) の [[定義的等価|定義的等価]] は、その引数 (β) に `fun` を適用し、Leanのカーネルは η までの項もチェックします。したがって、`rfl` は次の両方の式を証明します。

```lean
example (f : Nat → Nat) : (fun x => f x) = f := rfl
example : (fun (x : Nat) => (fun (y : Nat) => y) x) = (fun (y : Nat) => y) := rfl
```

Lean は両方の行をメッセージなしで受け入れます。

パッケージは、ルートからのパスによってサブタームの場所に名前を付けます。アプリケーションの関数は `f`、引数は `a`、$\lambda$ の本体は `b` となります。 `Redexes` は、最初のシンボルの場所によって左から右にリデックスのパスをリストし、`Contract` はパスでリデックスを短縮します。

```go file=examples/F7/ulc/reduce.go region=contract
// Contract contracts the redex at the path p of m, and gives the new term.
func Contract(m *Term, p Path) *Term {
    if p == "" {
        if IsBetaRedex(m) {
            return Beta(m.Fun.Body, m.Arg)
        }
        if IsEtaRedex(m) {
            return Shift(-1, 0, m.Body.Fun)
        }
        panic("no redex at the path")
    }
    switch p[0] {
    case 'f':
        return A(Contract(m.Fun, p[1:]), m.Arg)
    case 'a':
        return A(m.Fun, Contract(m.Arg, p[1:]))
    }
    return &Term{Kind: Lam, Name: m.Name, Body: Contract(m.Body, p[1:])}
}

```

$M = (\lambda x.x((\lambda y.y)x))((\lambda z.z)w)$ という用語には、ルートの $M$ 自体、パス `fba` の $(\lambda y.y)x$、およびパス `a` の $(\lambda z.z)w$ という 3 つの β-redexes があります。 `ExampleContract` は、最初に `fba` にあるもの、次に `a` にあるもの、次にルート (空のパス) にあるものというように、それらを次々に縮小し、それぞれの新しい用語をそのパスとともに出力します。

```text
fba (λx.xx)((λz.z)w)
a (λx.xx)w
 ww
```

項のリダクション グラフは、到達する項のセットと、その間のステップです。 $M$ のグラフには $10$ 項があり、@fig:ulc-opening は $(\lambda x.x x)((\lambda y.y)z)$ のグラフで $6$ 項があります。 η を使用すると、`Reducts` はさらに多くのステップを見つけます。 `ExampleReducts_eta` は、各項が 1 つの β ステップまたは η ステップで到達する項を出力します。

```text
λx.(λy.fy)x -> λy.fy
λx.(λy.y)x -> λy.y
λx.λy.fxy -> λx.fx
λx.xx ->
```

最初の項には 3 つのステップがあります。ルートの η、内部の β、および内部の $\lambda y.f y$ の η です。 3 つすべてが α まで同じ用語を与え、パッケージはそれを 1 回出力します。 2 番目のステップでも同じことが当てはまり、両方のステップで $\lambda y.y$ が得られます。 3 番目には、外側の $\lambda$ の内側に 1 つの η ステップがあります。 $\lambda x.x x$ は η-redex ではないため、最後の項にはステップがありません。

## 正規形と正規化

::: definition def:ulc-normalizing (項の正規化)
項 $M$ は、正規形であれば **弱い正規化** になります。無限シーケンス $M = M_0 \to_\beta M_1 \to_\beta M_2 \to_\beta \cdots$ がない場合、**強力に正規化**されます。 WN と SN は、弱い正規化項と強い正規化項のセットです。 $M \in \mathrm{SN}$ の場合、$\nu(M)$ は $M$ の最長の短縮の長さです。
:::

::: lean def:ulc-normalizing
:::

強い正規化という用語は弱い正規化です。つまり、永久に続けることができない縮小が正常な形で停止します。 $M \in \mathrm{SN}$ の場合、項には有限の数の冗長性があるため、番号 $\nu(M)$ が存在します。そのため、$M$ の縮小は、無限パスのない有限分岐ツリーを形成し、そのようなツリーは有限 (@exr:ulc-nu) です。強く正規化した項でも、グラフが大きくなり、短縮が長くなる可能性があります。 $(\lambda f.\lambda x.f(f x))(\lambda f.\lambda x.f(f x))$ という用語は、この章の最後にあるリンク セクションで説明されている用語による数値のコーディングで $2^2$ を計算します。リダクショングラフには $12$ 項があり、$\nu = 6$ 項もあります。パッケージの関数`Longest`は、グラフの検索により$\nu$を計算します。表では、カリーのコンビネータの 2 つである $S = \lambda x.\lambda y.\lambda z.x z(y z)$ と $K = \lambda x.\lambda y.x$ が、彼が基本関数 [@curry1958] としてとった閉項です。

```text
(λx.xx)((λy.y)z)               6 terms   ν = 3
(λx.x((λy.y)x))((λz.z)w)      10 terms   ν = 4
S K K                          9 terms   ν = 5
(λx.xx)(λy.(λz.z)y)            8 terms   ν = 4
```

すべての用語に正規形があるわけではありません。 $\omega = \lambda x.x x$ という用語はその引数をそれ自体に適用し、$\Omega = \omega\,\omega$ はそれをそれ自体に適用します。

::: proposition prop:ulc-omega (正規形を持たない項)
1. $\Omega = (\lambda x.x x)(\lambda x.x x)$ には $\Omega \to_\beta \Omega$ という 1 つの β ステップがあるため、弱い正規化ではありません。
2. $(\lambda x.y)\,\Omega$ は弱く正規化していますが、強く正規化していません。
3. $(\lambda x.x x x)(\lambda x.x x x)$ にはちょうど 1 つの削減があります。それは停止せず、その用語のサイズは $13, 20, 27, \dots$ であるため、用語が繰り返されることはありません。
:::

::: proof
1. 2 つの $\lambda$ 用語 $\lambda x.x x$ が標準形式であるため、$\Omega$ の唯一の redex は $\Omega$ 自体です。その契約は$(x x)[x := \lambda x.x x] = \Omega$です。したがって、$\Omega$ のすべての縮小は $\Omega \to_\beta \Omega \to_\beta \cdots$ となり、正規形に到達することはありません。
2. ルートを短縮すると、通常の形である $y[x := \Omega] = y$ が得られます。内部で $\Omega$ を短縮すると項が戻されるため、$(\lambda x.y)\,\Omega \to_\beta (\lambda x.y)\,\Omega \to_\beta \cdots$ は無限縮小になります。
3. サイズ $6$ の $D = \lambda x.x x x$ とし、$D$ のコピー $k + 2$ を含む $T_k = D D D \cdots D$ を左に括弧で囲み、$T_0 = D D$ と $T_{k+1} = T_k D$ とします。 $D$ という用語は通常の形式であるため、$T_k$ の唯一の redex は最初の $D D$ です。これを縮小すると、$D D$ の代わりに $(x x x)[x := D] = D D D$ が与えられるため、$T_k \to_\beta T_{k+1}$ になります。これが $T_k$ の唯一のステップです。したがって、$T_0$ の唯一の削減は $T_0 \to_\beta T_1 \to_\beta T_2 \to_\beta \cdots$ です。 $T_k$のサイズは$13 + 7k$であり、$T_k$は通常形ではありません。
:::

::: lean prop:ulc-omega
:::

@fig:ulc-omega は、$\Omega$ と $(\lambda x.y)\,\Omega$ のグラフ、および $K I \Omega$ のグラフを描画します。ここで、$I = \lambda x.x$: 2 つのステップで $\lambda x.x$ に到達し、最初の 2 つの項のそれぞれにそれ自体へのステップがあります。

::: figure fig:ulc-omega {fig=f7-ulc-omega width=1.0}
ループを含む 3 つの削減グラフ。左、$\Omega$ はそれ自体にのみ縮小するため、正規形はありません。中央の $(\lambda x.y)\,\Omega$ は 1 ステップで正規形 $y$ に到達しますが、ループ全体で無限の縮小も行われます。そうですね、$(\lambda x.\lambda y.x)(\lambda x.x)\,\Omega$ は 2 つのステップで $\lambda x.x$ に到達し、最初の 2 つの項にはループがあります。通常のフォームのボックスには独自の色があり、ループには別の色があります。
:::

$\Omega$ を削減するプログラムは、同じ用語を再度参照して停止する可能性があります。 $(\lambda x.x x x)(\lambda x.x x x)$ の削減は用語を繰り返すことはないため、このテストは役に立ちません。すべての項に対して機能するテストはありません。チャーチは、項が正規形 [@church1936a] であるかどうかを決定するアルゴリズムがないことを証明し、F5 はこの問題を計算可能性の一部として取り上げました。

::: check chk:ulc-beta-eta
1. $(\lambda x.\lambda y.y x)\,a\,(\lambda z.z)$ を通常の形式に還元します。
2. $\lambda x.(\lambda y.y)x$はη-redexですか？ $\lambda x.f x x$ですか？
3. $K I \Omega$ は弱い正規化ですか?強く正常化していますか？
:::
