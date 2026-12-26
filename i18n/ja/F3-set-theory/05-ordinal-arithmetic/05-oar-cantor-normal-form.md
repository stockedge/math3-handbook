---
title: カントール正規形
---

それぞれの自然数には、基数 10 の表記法が 1 つと、他のそれぞれの基数 $b \ge 2$ の表記法が 1 つだけあります。順序数ベース $b \ge 2$ の場合も同様です。基数 $\omega$ では、桁は自然数であり、表記はカントール正規形です。

## 標準形

::: definition def:oar-normal-form (正規形)
$b \ge 2$ を順序数とします。順序数 $\alpha$ の *base-$b$ 標準形式* は式です

$$
\alpha = b^{\beta_1} \cdot \gamma_1 + b^{\beta_2} \cdot \gamma_2 + \dots + b^{\beta_k} \cdot \gamma_k
$$ {#eq:oar-normal-form}

$k \ge 0$、指数 $\beta_1 > \beta_2 > \dots > \beta_k$、および数字 $0 < \gamma_i < b$。 $k = 0$ の場合、合計は空であり、$\alpha = 0$ です。 $b = \omega$ の場合、数字は自然数 $c_i > 0$ で、式は $\alpha$ の **カントール正規形** です。

$$
\alpha = \omega^{\beta_1} \cdot c_1 + \dots + \omega^{\beta_k} \cdot c_k 。
$$
:::

::: lean def:oar-normal-form
:::

自然数 $b$ と自然数 $\alpha$ の場合、指数も自然数であり、基数 $b$ の正規形は、基数 $b$ から数字 $0$ を省略した通常の表記です。たとえば、基数 2 の $35 = 2^5 + 2^1 + 2^0$ です。

最初の補助定理は、正規形をその主要項によって制限します。

::: lemma lem:oar-normal-bound (標準形式は次のべき乗を下回ります)
$\beta_1 > \dots > \beta_k$ と $0 < \gamma_i < b$、$k \ge 1$ の場合、

$$
b^{\beta_1} \le b^{\beta_1} \cdot \gamma_1 + \dots + b^{\beta_k} \cdot \gamma_k < b^{\beta_1} \cdot (\gamma_1 + 1) \le b^{\beta_1 + 1} 。
$$
:::

::: proof
最初の不等式は $\gamma_1 \ge 1$ として成立します。最後は $\gamma_1 + 1 \le b$ として保持されます。中央のものでは、$k$ で誘導を使用します。 $k = 1$ の場合、$b^{\beta_1} \cdot \gamma_1$ という用語は $b^{\beta_1} \cdot \gamma_1 + b^{\beta_1} = b^{\beta_1} \cdot (\gamma_1 + 1)$ よりも小さくなります。仮説によれば、$k > 1$ の場合、テール $b^{\beta_2} \cdot \gamma_2 + \dots$ は $b^{\beta_2 + 1} \le b^{\beta_1}$ よりも小さくなります。左側に $b^{\beta_1} \cdot \gamma_1$ を追加し、@prop:oar-add-laws のパート 3 を使用します。
:::

::: lean lem:oar-normal-bound
:::

## 存在感と独自性

::: theorem thm:oar-cantor-normal-form (カントール標準形)
$b \ge 2$ にしましょう。各順序数 $\alpha$ には、基本 $b$ 正規形が 1 つだけあります。特に、各順序数 $\alpha > 0$ は次のように一方向でのみ記述できます。

$$
\alpha = \omega^{\beta_1} \cdot c_1 + \dots + \omega^{\beta_k} \cdot c_k
$$

$\beta_1 > \dots > \beta_k$ と自然数 $c_i > 0$ を使用します。
:::

::: proof
*存在* $\alpha$ では誘導を使用します。 $\alpha = 0$ の場合は、$k = 0$ を使用します。 $\alpha > 0$にして、$S = \{\beta : b^\beta \le \alpha\}$にしてみましょう。 $0$ が含まれており、各要素は @prop:oar-exp-laws のパート 6 までに最大でも $\alpha$ です。 $\beta_1 = \sup S$にしましょう。 @prop:oar-exp-laws、$b^{\beta_1} = \sup \{b^\beta : \beta \in S\} \le \alpha$ のパート 7 により、$\beta_1$ が $S$ の最大の要素になります。 @thm:oar-division で割る:

$$
\alpha = b^{\beta_1} \cdot \gamma_1 + \rho , \qquad \rho < b^{\beta_1} 。
$$

ここでは $\gamma_1 > 0$、それ以外の場合は $\alpha = \rho < b^{\beta_1}$ です。それ以外の場合は $\alpha \ge b^{\beta_1} \cdot b = b^{\beta_1 + 1}$、および $\beta_1 + 1 \in S$ となるため、$\gamma_1 < b$ となります。今は $\rho < b^{\beta_1} \le \alpha$ なので、仮説によれば $\rho$ は正規形になります。 $\rho > 0$ の場合、その主要指数 $\beta_2$ には $b^{\beta_2} \le \rho < b^{\beta_1}$ があるため、@prop:oar-exp-laws のパート 4 による $\beta_2 < \beta_1$ になります。通常形式の $\rho$ の前に $b^{\beta_1} \cdot \gamma_1$ という用語を置きます。

*独自性* 再び $\alpha$ の帰納法による。 $\alpha > 0$ の正規形 @eq:oar-normal-form を取ります。 @lem:oar-normal-bound、$b^{\beta_1} \le \alpha < b^{\beta_1 + 1}$により、$\beta_1$は$b^\beta \le \alpha$を備えた最大の$\beta$になります。末尾の $\rho = b^{\beta_2} \cdot \gamma_2 + \dots$ は $b^{\beta_2 + 1} \le b^{\beta_1}$ より小さいため、$\alpha = b^{\beta_1} \cdot \gamma_1 + \rho$ は $\alpha$ を $b^{\beta_1}$ で割ったもので、$\gamma_1$ と $\rho$ は @thm:oar-division の商と余りになります。したがって、$\beta_1$、$\gamma_1$、および $\rho$ は、$\alpha$ にのみ依存します。 $\rho < \alpha$ と同様に、仮説によれば、$\rho$ には正規形が 1 つだけあります。
:::

::: lean thm:oar-cantor-normal-form
:::

関連する順序数を使用して計算できれば、証明はアルゴリズムになります。つまり、最大 $\alpha$ である最大電力 $b^{\beta_1}$ を取得し、割り、余りを繰り返します。 10 を底とする自然数の場合、これは桁を見つける通常の方法です。

::: example ex:oar-normal-forms (標準形)
1. $(\omega + 1) \cdot 2 = \omega \cdot 2 + 1 = \omega^1 \cdot 2 + \omega^0 \cdot 1$、作: @sec:oar-multiplication。
2. $\omega \cdot 3 + \omega^2 = \omega^2$: $\alpha = \omega \cdot 3 + \omega^2$ の先頭のべき乗は $\omega^2$、$\omega^2$ による商は $1$、余りは $0$ です。左側の小項は吸収されます。
3. $2^{\omega + 1} = 2^\omega \cdot 2 = \omega \cdot 2$。基数 2 では、この順序数は単一項 $2^{\omega + 1}$ であり、基数 $\omega$ では $\omega \cdot 2$ です。
4. 順序数 $\omega^{\omega + 1} \cdot 2 + \omega^3 + 5$ はカントール標準形式です。その指数 $\omega + 1$、$3$、$0$ も正規形です: $\omega + 1 = \omega^1 + \omega^0$、$3 = \omega^0 \cdot 3$、そして $\omega^1$ の指数 $1$ は $\omega^0$ です。
:::

## 樹木としての通常の形態

例のパート 4 では、指数も正規形式で書き込み、次にその指数も書き込みます。結果は、@fig:oar-cnf-tree で描画された木です。各ノードは $\omega^\beta \cdot c$ という用語です。これは係数 $c$ を保持し、その子は $\beta$ の正規形の項です。葉は $\omega^0 \cdot c = c$ という用語です。

::: figure fig:oar-cnf-tree {fig=f3-oar-cnf-tree width=0.85}
ツリーとしての $\omega^{\omega + 1} \cdot 2 + \omega^3 + 5$ のカントール標準形。ルートには各用語に 1 つの子があります。項 $\omega^\beta \cdot c$ の下には、指数 $\beta$ の正規形の項がぶら下がっています。指数 $0$ の項はリーフです。
:::

指数は $\alpha$ より小さい必要はありません。 @prop:oar-exp-laws のパート 6 では $\beta_1 \le \omega^{\beta_1} \le \alpha$ が得られますが、等号が成り立ちます。$\omega^\varepsilon = \varepsilon$ の場合、$\varepsilon$ の正規形は $\omega^\varepsilon$ であり、そのツリーは有限ではありません。次のセクションでは、順序数 $\varepsilon_0$ より下ではこれが起こらないことを示しています。

::: check chk:oar-cantor-normal-form
1. $\omega \cdot 2 + 3 + \omega$ と $(\omega^2 + 1) \cdot \omega$ をカントール正規形で書きます。
2. 自然数 $100$ を、base-$3$ 正規形で書きます。
3. $\omega^\omega$ を基本 $2$ の正規形式で記述します。 ($2^\omega = \omega$を使用してください。)
:::
