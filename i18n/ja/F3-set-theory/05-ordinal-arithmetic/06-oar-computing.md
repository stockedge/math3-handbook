---
title: 標準形式での計算
---

標準形式は、そのツリーが有限である場合、有限オブジェクトになります。その後、プログラムは 2 つの順序数を比較し、それらを加算したり乗算したりすることができ、ツリーのみを操作します。このセクションではルールとアルゴリズムを示し、ツリーが有限でなくなる順序 $\varepsilon_0$ を見つけます。

## 比較

::: proposition prop:oar-normal-compare (標準形の比較)
$\alpha = \omega^{\beta_1} \cdot c_1 + \dots + \omega^{\beta_k} \cdot c_k$ と $\alpha' = \omega^{\beta'_1} \cdot c'_1 + \dots + \omega^{\beta'_m} \cdot c'_m$ をカントール正規形とする。次に、次のいずれかが当てはまる場合、$\alpha < \alpha'$ となります。

1. $\alpha$ の項は、$\alpha'$ および $k < m$ の最初の $k$ 項です。
2. 用語が異なる最初のインデックス $i$、$\beta_i < \beta'_i$、または $\beta_i = \beta'_i$ と $c_i < c'_i$。
:::

::: proof
$\delta$ を 2 つの形式が最初に共有する項の合計とし、$\alpha = \delta + \rho$ と $\alpha' = \delta + \rho'$ とします。 @prop:oar-add-laws、$\alpha < \alpha'$のパート3によって、ちょうど$\rho < \rho'$のとき。ケース 1 の場合、$\rho = 0 < \rho'$。ケース 2 では、$\omega^\beta \cdot c$ と $\omega^{\beta'} \cdot c'$ を $\rho$ と $\rho'$ の主要な項とします。 $\beta < \beta'$ の場合、@lem:oar-normal-bound は $\rho < \omega^{\beta + 1} \le \omega^{\beta'} \le \rho'$ になります。 $\beta = \beta'$ と $c < c'$ の場合、$\rho < \omega^\beta \cdot (c + 1) \le \omega^\beta \cdot c' \le \rho'$ になります。 2 つのケースとその鏡像は、$\alpha \ne \alpha'$ のすべてのペアをカバーしているため、その逆も当てはまります。
:::

したがって、正規形は辞書の単語と同じように、ツリーの 1 レベル下の同じルールによって指数が比較されます。

::: algorithm alg:oar-compare (2 つの正規形を比較する)
1. $i = 1, 2, \dots$ の場合、$\alpha$ と $\alpha'$ の両方には $i$ 番目の項があります
2. |このアルゴリズムにより $\beta_i$ と $\beta'_i$ を比較します。異なる場合は結果を返す
3. | $c_i \ne c'_i$の場合: $c_i < c'_i$の場合は$\alpha < \alpha'$を返し、それ以外の場合は$\alpha > \alpha'$を返します。
4. $\alpha'$ にさらに用語がある場合: $\alpha < \alpha'$ を返します
5. $\alpha$ にさらに用語がある場合: $\alpha > \alpha'$ を返します
6. $\alpha = \alpha'$を返す
:::

パッケージ `examples/F3/cnf` は、順序数をその項のリストとして格納し、各項を指数 (やはりそのようなリスト) と係数として格納します。空のリストは $0$ です。関数 `Compare` は @alg:oar-compare です。

```go file=examples/F3/cnf/cnf.go region=compare
for i := 0; i < len(a) && i < len(b); i++ {
    if c := Compare(a[i].Exp, b[i].Exp); c != 0 {
        return c // the larger leading exponent wins
    }
    if a[i].Coef != b[i].Coef {
        if a[i].Coef < b[i].Coef {
            return -1
        }
        return +1
    }
}
switch {
case len(a) < len(b):
    return -1 // a is an initial part of b
case len(a) > len(b):
    return +1
}
return 0
```

各呼び出しはツリーの 1 レベル下に進み、ツリーは有限であるため、再帰は停止します。

## 和と積

2 つの正規形の合計では、もう 1 つの事実が使用されます。$\omega$ のべき乗の左側にある小さな順序数が消えます。

::: lemma lem:oar-absorb (吸収)
$\xi < \omega^\gamma$の場合は$\xi + \omega^\gamma = \omega^\gamma$。
:::

::: proof
@prop:oar-add-laws、$\xi + \omega^\gamma \ge \omega^\gamma$ のパート 6 による。 $\gamma$ の帰納法によって $\le$ を証明します。 $\gamma = 0$ の場合、$\xi < 1$ は $\xi = 0$ になります。 $\gamma = \delta + 1$にしましょう。次に、$\omega^\gamma = \omega^\delta \cdot \omega = \sup_n \omega^\delta \cdot n$、つまり $n$ の場合は $\xi < \omega^\delta \cdot n$ になります。 @prop:oar-add-lawsのパート7により、

$$
\xi + \omega^\gamma = \sup_m (\xi + \omega^\delta \cdot m) \le \sup_m \omega^\delta \cdot (n + m) = \omega^\gamma 。
$$

$\gamma$を限界とする。次に、ある $\delta < \gamma$ に対して $\xi < \omega^\delta$、仮説により $\delta \le \eta < \gamma$ に対して $\xi + \omega^\eta = \omega^\eta$ が与えられます。これらの $\eta$ の上限を取ると、$\xi + \omega^\gamma = \omega^\gamma$ が得られます。
:::

::: lean lem:oar-absorb
:::

::: lemma lem:oar-normal-arith (正規形の和と積)
$\alpha = \omega^{\beta_1} \cdot c_1 + \rho$ をカントール標準形とし、残りの項を $\rho < \omega^{\beta_1}$ とします。

1. $\beta < \beta_1$ と $c \ge 1$ の場合は、$\omega^\beta \cdot c + \omega^{\beta_1} = \omega^{\beta_1}$。したがって、合計 $\alpha + \alpha'$ では、$\alpha'$ の先頭の指数 $\beta'$ より下の指数を持つ $\alpha$ の各項が吸収され、指数 $\beta'$ を持つ項が $\alpha'$ の先頭の項 $\omega^{\beta'} \cdot c + \omega^{\beta'} \cdot c' = \omega^{\beta'} \cdot (c + c')$ とマージされます。
2. 自然数 $n \ge 1$、$\alpha \cdot n = \omega^{\beta_1} \cdot (c_1 n) + \rho$ の場合。
3. $\beta \ge 1$、$\alpha \cdot \omega^\beta = \omega^{\beta_1 + \beta}$用。
:::

::: proof
1. $\omega^\beta \cdot c$ という用語は $\omega^{\beta + 1} \le \omega^{\beta_1}$ の下にあります。 @lem:oar-absorbを適用します。 $\beta'$ の下の $\alpha$ の項は、@lem:oar-normal-bound によって $\omega^{\beta'}$ の下の順序数に合計されるため、これらは $\omega^{\beta'}$ によって吸収され、$\alpha'$ の先頭の項による結合によって吸収されます。マージは分散性を残しています。
2. $n$ の誘導により。ケース$n = 1$はクリアです。次に、パート 1 によって $\alpha \cdot (n + 1) = \alpha \cdot n + \alpha = \omega^{\beta_1} \cdot (c_1 n) + \rho + \omega^{\beta_1} \cdot c_1 + \rho$、および $\rho + \omega^{\beta_1} \cdot c_1 = \omega^{\beta_1} \cdot c_1$ となります。左の分配により $\omega^{\beta_1} \cdot (c_1 n + c_1) + \rho$ が得られます。
3. パート 2 と @lem:oar-normal-bound、$\omega^{\beta_1} \cdot n \le \alpha \cdot n < \omega^{\beta_1 + 1}$ ごとに $n \ge 1$ ごとに。至高をとって、$\alpha \cdot \omega = \omega^{\beta_1} \cdot \omega = \omega^{\beta_1 + 1}$。 $\beta \ge 1$ の場合は、$\beta = 1 + \beta'$ by @thm:oar-division と書き込みます。次に、@prop:oar-exp-laws のパート 2 による $\alpha \cdot \omega^\beta = \alpha \cdot \omega \cdot \omega^{\beta'} = \omega^{\beta_1 + 1} \cdot \omega^{\beta'} = \omega^{\beta_1 + \beta}$。
:::

::: lean lem:oar-normal-arith
:::

パート 1 は合計を与え、左分配性を備えたパート 2 と 3 は積を与えます。

$$
\alpha \cdot (\omega^{\beta'_1} \cdot c'_1 + \dots + \omega^{\beta'_m} \cdot c'_m) = \alpha \cdot \omega^{\beta'_1} \cdot c'_1 + \dots + \alpha \cdot \omega^{\beta'_m} \cdot c'_m 、
$$

ここで、各 $\alpha \cdot \omega^{\beta'_i} \cdot c'_i$ は $\omega^{\beta_1 + \beta'_i} \cdot c'_i$ ですが、$\beta'_m = 0$ を含む最後の項は $\alpha \cdot c'_m$ になります。

::: algorithm alg:oar-add (2 つの正規形の合計)
1. $\alpha' = 0$の場合: $\alpha$を返します
2. $\omega^{\beta'} \cdot c'$ を $\alpha'$ の先頭の項とし、$s$ を空のリストとする
3. $\alpha$ の各項 $\omega^\beta \cdot c$ を順番に
4. | $\beta > \beta'$の場合: $\omega^\beta \cdot c$を$s$に追加します
5. | $\beta = \beta'$ の場合: $\omega^{\beta'} \cdot (c + c')$ と $\alpha'$ の他の項を $s$ に追加し、$s$ を返します。
6. | $\beta < \beta'$ の場合: $\alpha'$ の条件を $s$ に追加し、$s$ を返します。
7. $\alpha'$ の項を $s$ に追加し、$s$ を返します
:::

::: algorithm alg:oar-mul (2 つの正規形の積)
1. $\alpha = 0$ または $\alpha' = 0$ の場合: $0$ を返します
2. $\omega^{\beta_1} \cdot c_1$ を $\alpha$ の先頭の項とし、$\rho$ を $\alpha$ の残りの項とします。
3. $p = 0$を設定
4. $\alpha'$ の各項 $\omega^\beta \cdot c$ を順番に
5. | $\beta = 0$の場合: @alg:oar-addにより$p = p + (\omega^{\beta_1} \cdot (c_1 c) + \rho)$を設定
6. |それ以外の場合: @alg:oar-add によって $p = p + \omega^{\beta_1 + \beta} \cdot c$ を設定します
7. $p$を返す
:::

6 行目の指数 $\beta_1 + \beta$ は正規形の合計であるため、@alg:oar-mul は 1 レベル下の @alg:oar-add を呼び出します。囲碁では:

```go file=examples/F3/cnf/cnf.go region=add
if b.IsZero() {
    return a
}
e := b[0].Exp
var s Ord
for _, t := range a {
    switch c := Compare(t.Exp, e); {
    case c > 0:
        s = append(s, t) // a term above the head of b survives
    case c == 0:
        s = append(s, Term{Exp: e, Coef: t.Coef + b[0].Coef})
        return append(s, b[1:]...)
    default:
        return append(s, b...) // the rest of a is absorbed by b
    }
}
return append(s, b...)
```

```go file=examples/F3/cnf/cnf.go region=mul
if a.IsZero() || b.IsZero() {
    return nil
}
var p Ord
for _, t := range b { // a · (ω^β₁·c₁ + ⋯) = a·ω^β₁·c₁ + ⋯, by left distributivity
    if t.Exp.IsZero() {
        // a · c = ω^α₁·(a₁·c) + the rest of a, for a natural c > 0
        q := append(Ord{{Exp: a[0].Exp, Coef: a[0].Coef * t.Coef}}, a[1:]...)
        p = Add(p, q)
    } else {
        // a · ω^β = ω^(α₁ + β): the lower terms of a are absorbed
        p = Add(p, Ord{{Exp: Add(a[0].Exp, t.Exp), Coef: t.Coef}})
    }
}
return p
```

::: example ex:oar-computing (製品)
$\alpha = \omega^2 + \omega$ と $\alpha' = \omega \cdot 2 + 3$ とします。 $\alpha$ の先頭用語は $\omega^2$ および $\rho = \omega$ です。 $\alpha'$ の $\omega \cdot 2$ という用語は $\omega^{2 + 1} \cdot 2 = \omega^3 \cdot 2$ になります。 $3$ という用語は $\omega^2 \cdot 3 + \omega$ を表します。ということで$\alpha \cdot \alpha' = \omega^3 \cdot 2 + \omega^2 \cdot 3 + \omega$。パッケージのテストでは、この種の結果が法則に照らしてチェックされます。ランダムな正規形を描画し、両方の演算と左分配性の結合性をテストします。
:::

## 順序数 $\varepsilon_0$

正規形のツリーは、各指数がそれが属する順順序数より小さい限り有限です。これが失敗する最初の順序数は、$\beta \mapsto \omega^\beta$ の固定小数点です。

::: definition def:oar-epsilon-number (イプシロン数)
**イプシロン番号**は、$\varepsilon$ と $\omega^\varepsilon = \varepsilon$ の順序数です。
:::

::: lean def:oar-epsilon-number
:::

マップ $\beta \mapsto \omega^\beta$ は、@prop:oar-exp-laws のパート 4 および 7 による通常の関数です。したがって、@thm:tfr-fixed-point は、各順序数の上に固定点があり、最小のものはマップの反復の最高点であると述べています。タワーは $\omega$ から始まります。

$$
e_0 = \omega 、 \qquad e_{n + 1} = \omega^{e_n} 、 \qquad \varepsilon_0 = \sup \{e_n : n < \omega\} 。
$$ {#eq:オールイプシロンゼロ}

したがって、@fig:oar-epsilon-tower が示すように、$\varepsilon_0$ は $\omega, \omega^\omega, \omega^{\omega^\omega}, \dots$ の限界です。

::: figure fig:oar-epsilon-tower {fig=f3-oar-epsilon-tower width=0.9}
$\omega$、$\omega^\omega$、$\omega^{\omega^\omega}$ などのタワーが、$\varepsilon_0$ に向かって密集する順序数の線上のマークとして描画されます。各マークは $\omega$ をその前のマークまで上げます。それらすべての後の最初の順序数は、$\varepsilon_0$ および $\omega^{\varepsilon_0} = \varepsilon_0$ です。
:::

::: proposition prop:oar-epsilon-zero (最小のイプシロン数)
1. $\omega^{\varepsilon_0} = \varepsilon_0$、および各イプシロン番号 $\varepsilon$ には $\varepsilon_0 \le \varepsilon$ があります。
2. $0 < \alpha < \varepsilon_0$ の場合、$\alpha$ のカントール正規形の指数は $\alpha$ より小さくなります。
3. したがって、$\varepsilon_0$ の下の各順序数は、@fig:oar-cnf-tree のように正規形の有限ツリーになります。逆に、各ノードの指数が厳密に減少する各有限ツリーは、$\varepsilon_0$ より下の順順序数の正規形になります。
:::

::: proof
1. 順序数の $\varepsilon_0$ は制限であり、$e_n$ はその中で最終的なものであるため、@prop:oar-exp-laws のパート 7 は $\omega^{\varepsilon_0} = \sup_n \omega^{e_n} = \sup_n e_{n + 1} = \varepsilon_0$ を与えます。 $\omega^\varepsilon = \varepsilon$にしましょう。自然数 $n$ には $\omega^n = n$ がないため、$\varepsilon \ge \omega = e_0$ になります。 $e_n \le \varepsilon$の場合は$e_{n + 1} = \omega^{e_n} \le \omega^\varepsilon = \varepsilon$。つまり、$e_n \le \varepsilon$と$\varepsilon_0 \le \varepsilon$がそれぞれです。
2. $\beta_1$ を主指数とします。次に、$\omega^{\beta_1} \le \alpha$、@prop:oar-exp-laws のパート 6 による $\beta_1 \le \omega^{\beta_1}$。 $\beta_1 = \alpha$ の場合は、$\omega^\alpha = \alpha$ (パート 1 で除外される $\varepsilon_0$ よりも小さいイプシロン数) になります。したがって、指数は最大でも $\beta_1 < \alpha$ です。
3. パート 2 では、$\alpha$ の各指数は $\alpha$ より小さくなり、その各指数は再び小さくなります。順順序数の降順シーケンスは有限 (@prop:wo-basic-facts) であるため、ツリーの各分岐は終了し、ツリーは $\alpha$ の帰納法によって有限になります。逆の場合は、木の高さに帰納法を使用します。空のツリーは $0$ です。ツリーの指数が $\varepsilon_0$ を下回る場合、その数は有限であるため、すべてが 1 $e_n$ を下回ります。次に、@lem:oar-normal-bound は $\omega^{\beta_1 + 1} \le \omega^{e_n} = e_{n + 1}$ の下にツリーを配置します。
:::

::: lean prop:oar-epsilon-zero
:::

次のイプシロン番号 $\varepsilon_1$ は、$\varepsilon_0 + 1$、$\omega^{\varepsilon_0 + 1}$、$\omega^{\omega^{\varepsilon_0 + 1}}$ などの制限です。 $\varepsilon_0$ の通常の形式は $\omega^{\varepsilon_0}$ で、終わりのない木です。パッケージ `examples/F3/cnf` は有限ツリーのみを認識するため、$\varepsilon_0$ 以下で停止します。

::: check chk:oar-computing
1. $\omega^{\omega} \cdot 2 + 1$ と $\omega^{\omega + 1}$、および $\omega^3 \cdot 5 + \omega$ と $\omega^3 \cdot 5 + 7$ を比較してください。
2. $(\omega^3 + \omega \cdot 2 + 1) + (\omega^2 \cdot 4 + 3)$ と $(\omega + 1) \cdot (\omega + 1) \cdot (\omega + 1)$ を計算します。
3. $\omega^{\omega^{\omega^\omega}} + 1$ は $\varepsilon_0$ より下ですか? $\varepsilon_0 + 1$ はイプシロン数ですか?
:::
