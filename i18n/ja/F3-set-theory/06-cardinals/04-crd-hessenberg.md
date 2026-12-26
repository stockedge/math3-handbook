---
title: 枢機卿とそれ自体との積
---

最後のセクションの組み合わせは、$\aleph_0 \cdot \aleph_0 = \aleph_0$ であることを示しています。このセクションの主定理は、各無限基数に対して同じ事実です: $\kappa \cdot \kappa = \kappa$。この証明では、順序数のペアに適切な順序が付けられ、$\omega_\alpha$ からのペアの型が $\omega_\alpha$ であることが帰納法によって示されます。

## 正規の順序

Cantor のリストでは、対角線 $x + y$ によってペアが順序付けされています。より大きな順順序数の場合、第 5 章の合計は対称ではないため、代わりに最大値を使用します。 @fig:crd-opening のように、ペアは正方形ごとにリストされます。

::: definition def:crd-canonical-order (正規の順序)
順序数のペアの場合、$(\alpha, \beta) \lhd (\gamma, \delta)$ の場合

1. $\max(\alpha, \beta) < \max(\gamma, \delta)$、または
2. $\max(\alpha, \beta) = \max(\gamma, \delta)$ および $\alpha < \gamma$、または
3. $\max(\alpha, \beta) = \max(\gamma, \delta)$、$\alpha = \gamma$、$\beta < \delta$。

この関係は、順序数のペアの正規の順序です。
:::

::: lean def:crd-canonical-order
:::

順序は最初にシェルを比較し、1 つのシェル内では辞書編集順序になります。したがって、左から右に比較して、トリプル $(\max(\alpha, \beta), \alpha, \beta)$ によってペアを順序付けします。

::: proposition prop:crd-canonical-order (正規の順序は正しい順序です)
1. 各順序数 $\theta$ について、正規順序は $\theta \times \theta$ で適切な順序です。
2. $\delta = \max(\beta, \gamma)$ の場合、$(\beta, \gamma)$ のそれぞれの前身は $(\delta + 1) \times (\delta + 1)$ にあります。
3. 集合 $\theta \times \theta$ は、順序数のすべてのペアにおける正規順序の初期セグメントです。
:::

::: proof
1. マップ $(\alpha, \beta) \mapsto (\max(\alpha, \beta), \alpha, \beta)$ は単射的であり、正準順序を $\theta \times \theta \times \theta$ の辞書編集順序に伝えます。この注文は @prop:wo-lex-product によって 2 回使用されており、良好な注文です。適切な順序のサブセットは適切に順序付けされています。
2. 前世代の $(\alpha, \alpha')$ には $\max(\alpha, \alpha') \le \delta$ があるため、$\alpha \le \delta$ と $\alpha' \le \delta$ になります。
3. $(\alpha, \alpha') \lhd (\beta, \gamma)$と$\beta, \gamma < \theta$なら$\max(\alpha, \alpha') \le \max(\beta, \gamma) < \theta$、つまり$(\alpha, \alpha') \in \theta \times \theta$。
:::

::: lean prop:crd-canonical-order
:::

$\omega \times \omega$ では、正方形 $n \times n$ は最初の $n^2$ ペアを保持します。 $m$ のシェルは、$m$ ペア $(0, m), \dots, (m - 1, m)$ を保持し、次に $m + 1$ ペア $(m, 0), \dots, (m, m)$ を保持します。これにより、各ペアの位置が決まります。

::: algorithm alg:crd-canonical-order ($\omega \times \omega$ の標準的な順序で配置します)
1. 入力: 自然数のペア $(x, y)$
2. $m = \max(x, y)$、ペアのシェルを設定します
3. $x < m$の場合: $m^2 + x$を返します
4. それ以外の場合: $m^2 + m + y$ を返す
:::

囲碁では、場所とその逆位置は次のようになります。

```go file=examples/F3/pairing/pairing.go region=canonical
m := max(x, y) // the shell of the pair
if x < m {
    return m*m + x // (0, m), (1, m), ..., (m-1, m)
}
return m*m + m + y // then (m, 0), (m, 1), ..., (m, m)
```

```go file=examples/F3/pairing/pairing.go region=canonical-inverse
m := isqrt(z) // the shell: m*m <= z < (m+1)*(m+1)
r := z - m*m
if r < m {
    return r, m
}
return m, r - m
```

テストでは、その場所が順序と一致していることを確認し、$(a, b)$ の場所が小さい場合に $(a, b) \lhd (c, d)$ が正確に一致するようにします。また、各正方形 $n \times n$ が $n^2$ の下の場所 ($n \le 300$) を占めているかどうかもチェックします。したがって、$\omega \times \omega$ の正規順序のタイプは $\omega$ になります。

## ヘッセンベルグの定理

::: theorem thm:crd-hessenberg (ヘッセンベルグの定理)
各順序数 $\alpha$ について、$\omega_\alpha \times \omega_\alpha$ の正規順序は順序タイプ $\omega_\alpha$ になります。したがって、無限基数 $\kappa$ ごとに $\aleph_\alpha \cdot \aleph_\alpha = \aleph_\alpha$、および $\kappa \cdot \kappa = \kappa$ となります。
:::

::: proof
$\alpha$ では @thm:tfr-induction による誘導を使用します。結果が各 $\xi < \alpha$ に当てはまると仮定し、$\theta$ を $\omega_\alpha \times \omega_\alpha$ の正規順序のタイプとします。

まずは$\omega_\alpha \le \theta$。マップ $\beta \mapsto (\beta, \beta)$ は $\omega_\alpha$ を $\omega_\alpha \times \omega_\alpha$ に送信し、順序を維持します。適切な順序から適切な順序への順序保持マップでは、タイプを下げることはできません。そのイメージのタイプは $\omega_\alpha$ であり、整然とした順序のサブセットは最大でも全体のタイプを持ちます。

ここで、$\omega_\alpha < \theta$ と仮定します。次に、$\theta$ から $\omega_\alpha \times \omega_\alpha$ への同型写像は、順序数 $\omega_\alpha$ をあるペア $(\beta, \gamma)$ に送信します。その前任者は $\omega_\alpha$ タイプのセットを形成しているため、$\aleph_\alpha$ という番号が付けられます。 $\delta = \max(\beta, \gamma)$にしましょう。 @prop:crd-canonical-order ということは、これらすべての前任者は $(\delta + 1) \times (\delta + 1)$ にあります。

$\delta < \omega_\alpha$ と $\omega_\alpha$ は無限極限順序数であるため、$\delta + 1 < \omega_\alpha$ も同様です。 $\mu = |\delta + 1|$ とし、$\omega_\alpha$ を初期値として $\mu < \aleph_\alpha$ とします。 $\mu$ が有限である場合、$\mu \cdot \mu$ は有限です。 $\mu$ が無限大の場合、ある $\xi < \alpha$ に対して @prop:crd-alephs により $\mu = \aleph_\xi$、帰納法仮説により $\mu \cdot \mu = \mu$ となります。いずれにしても$|(\delta + 1) \times (\delta + 1)| < \aleph_\alpha$。しかし、このセットには $\aleph_\alpha$ の先行モデルが保持されていますが、これは誤りです。ということで$\theta = \omega_\alpha$。

注文タイプ $\omega_\alpha$ は、$\omega_\alpha \times \omega_\alpha$ から $\omega_\alpha$ への全単射を与えるため、$\aleph_\alpha \cdot \aleph_\alpha = \aleph_\alpha$ になります。それぞれの無限基数は $\aleph_\alpha$ です。
:::

::: lean thm:crd-hessenberg
:::

@fig:crd-canonical-square は証明のステップを示します。 $\omega_\alpha$ の位置にあるペアには $\aleph_\alpha$ の前身がありますが、それらは小さすぎる正方形に収まります。

::: figure fig:crd-canonical-square {fig=f3-crd-canonical-square width=0.45}
$\omega_\alpha \times \omega_\alpha$ の正規の順序でのペアの前任者。 $\max(\beta, \gamma) = \delta$ の場合、$(\beta, \gamma)$ より前の各ペアは、影付きの四角形 $(\delta + 1) \times (\delta + 1)$ 内にあります。
:::

この定理は、2 つの基数が無限である場合、その和と積を求めます。

::: proposition prop:crd-max (和と積は最大値です)
$\kappa$ と $\lambda$ を基数とし、そのうちの少なくとも 1 つが無限であるとします。それから

$$
\kappa + \lambda = \max(\kappa, \lambda),
$$

両方がゼロ以外の場合は、$\kappa \cdot \lambda = \max(\kappa, \lambda)$。
:::

::: proof
無限基数である $\mu = \max(\kappa, \lambda)$ とします。 @prop:crd-laws のパート 5 と $2 \le \mu$ により、

$$
\mu \le \kappa + \lambda \le \mu + \mu = 2 \cdot \mu \le \mu \cdot \mu = \mu,
$$

最後に@thm:crd-hessenbergを使用します。 $\kappa$ と $\lambda$ がゼロ以外の場合は、$\mu = \mu \cdot 1 \le \kappa \cdot \lambda \le \mu \cdot \mu = \mu$。
:::

::: lean prop:crd-max
:::

つまり、$\aleph_3 + \aleph_5 = \aleph_3 \cdot \aleph_5 = \aleph_5$、および$\aleph_0 \cdot \aleph_1 = \aleph_1$です。サイズ $\aleph_\alpha$ のセットは、サイズ $\aleph_\alpha$ の 2 つのセットと、サイズ $\aleph_\alpha$ の $\aleph_\alpha$ セットの素結合です。帰納法により、各無限 $\kappa$ および各自然 $n \ge 1$ の $\kappa^n = \kappa$ になります。ここで、$\kappa^n$ は、$n$ 係数 $\kappa$ の積です。

::: pitfall
このセクションの各ステップでは適切な順序が使用されます。順序が整っていないセット $A$ の場合、ZF は $A \times A \approx A$ を証明しません。 Tarski は、「各無限集合 $A$ に対する $A \times A \approx A$」というステートメントが選択公理を暗示していることを証明しました。
:::

::: check chk:crd-hessenberg
1. $\omega \times \omega$ の最初の 10 ペアを正規の順序でリストします。
2. @alg:crd-canonical-order によって、正規の順序で $30$ が配置されているのはどのペアですか?
3. $\aleph_2 + \aleph_0 \cdot \aleph_1$ と $\aleph_\omega \cdot 5$ を計算します。
:::
