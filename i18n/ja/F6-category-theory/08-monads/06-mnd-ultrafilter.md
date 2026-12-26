---
title: 限外フィルターモナド
---

リストは正式な積であり、サブセットは正式な結合です。限外フィルターは正式な制限です。このセクションでは、$\mathsf{Set}$ にウルトラフィルター モナドを構築し、マネスの定理、つまりその代数はコンパクトなハウスドルフ空間であることを述べます。

## 関手とユニット

セット $X$ のウルトラフィルターは、各 $A \subseteq X$ (F3、@def:club-ultrafilter) の $A$ または $X \setminus A$ を含む $X$ の [[set-filter|filter]] $\mathcal{U}$ であることを思い出してください。 $\beta X$ を $X$ の限外フィルターのセットとします。マップ $f \colon X \to Y$ の場合、@prop:fil-image-ultrafilter による限外フィルターである $\beta f(\mathcal{U}) = f(\mathcal{U}) = \{B \subseteq Y : f^{-1}(B) \in \mathcal{U}\}$ とします。ユニット $\eta_X(x) = \{A \subseteq X : x \in A\}$ は、$x$ をその主要な限外フィルターに送信します。

有限集合では、各限外フィルターが主 (@prop:club-finite-principal) になります。したがって、$X$ が有限の場合、$\eta_X \colon X \to \beta X$ は全単射になります。 @fig:mnd-ultrafilter は、$3$ ポイント上の $3$ 限外フィルターを示します。

::: figure fig:mnd-ultrafilter {fig=f6-mnd-ultrafilter width=0.95}
$3$ 点セット $X$ の限外フィルターはその主要な限外フィルターであるため、$\beta X = X$ になります。各パネルは、$X = \{a, b, c\}$ の $8$ サブセットをハッセ図で示し、1 つの限外フィルターの $4$ メンバーをカラーで示します。左: $a$ を含むセットの限外フィルター。中央: $b$。右：$c$のもの。 $X$ のサブセットの $256$ ファミリのうち、正確に $3$ は限外フィルターであり、これらは $a$、$b$、および $c$ の主要な限外フィルターです。このプログラムは、有限交差およびスーパーセットの下で閉じられ、$\varnothing$ を含まず、$A$ または各 $A$ の補数を含むファミリをリストします。
:::

無限セットでは、有限の補数を持つセットがフィルターを形成します。限外フィルター補題 (@thm:club-ultrafilter-exists) によれば、これは限外フィルター内にあり、この限外フィルターには有限集合が含まれていないため、主ではありません。したがって、$\beta \mathbb{N}$ は $\mathbb{N}$ よりも大きくなります。パッケージ `monad` には、@alg:mnd-ultrafilter による $\{0, \dots, n - 1\}$ のウルトラフィルターがリストされています。

::: algorithm alg:mnd-ultrafilter (有限集合上の限外フィルター)
1. $X$ のサブセットの各ファミリー $\mathcal{F}$ について
2. | $\varnothing \in \mathcal{F}$ または $X \notin \mathcal{F}$ の場合、$\mathcal{F}$ を拒否します
3. |各 $A \subseteq X$: $A$ と $X \setminus A$ のどちらかが $\mathcal{F}$ にない限り、$\mathcal{F}$ を拒否します。
4. |各 $A, B \subseteq X$: $A \in \mathcal{F}$、$A \subseteq B$、および $B \notin \mathcal{F}$ の場合、または $A, B \in \mathcal{F}$ と $A \cap B \notin \mathcal{F}$ の場合は、$\mathcal{F}$ を拒否します。
5. | $\mathcal{F}$を記録する
:::

::: lean alg:mnd-ultrafilter
:::

$2^{2^n}$ ファミリがあり、各テストには $O(4^n)$ ステップがかかるため、プログラムは $n = 4$ で停止します。すべての主要な $n$ ウルトラフィルターを正確に検出します。以下は、サブセットをビット マスクとして使用した 1 つのファミリーのテストです。

```go file=examples/F6/monad/monad.go region=ultrafilter
ok := !in(0) && in(full)
for a := 0; a <= full && ok; a++ {
    if in(a) == in(full&^a) { // exactly one of A and X \ A
        ok = false
    }
    for b := 0; b <= full && ok; b++ {
        if in(a) && a&b == a && !in(b) { // upward closed
            ok = false
        }
        if in(a) && in(b) && !in(a&b) { // closed under ∩
            ok = false
        }
    }
}
```

## 掛け算

$A \subseteq X$ の場合は、$\widehat{A} = \{\mathcal{U} \in \beta X : A \in \mathcal{U}\}$ とします。次に、$\widehat{A \cap B} = \widehat{A} \cap \widehat{B}$、$\widehat{X \setminus A} = \beta X \setminus \widehat{A}$、$\widehat{\varnothing} = \varnothing$。 $\beta X$ 上のウルトラフィルター $\mathfrak{U}$ の場合は、次のように入力します。
$$ \mu_X(\mathfrak{U}) = \{A \subseteq X : \widehat{A} \in \mathfrak{U}\} . $$
$\widehat{A}$ の 3 つのルールは、$\mu_X(\mathfrak{U})$ が $X$ のウルトラフィルターであることを示しています。モナドの法則は、これらのセットを使用した計算です。

1. $\mu_X(\eta_{\beta X}(\mathcal{U})) = \{A : \mathcal{U} \in \widehat{A}\} = \mathcal{U}$。
2. $\eta_X^{-1}(\widehat{A}) = A$、つまり$\mu_X(\beta \eta_X(\mathcal{U})) = \{A : \eta_X^{-1}(\widehat{A}) \in \mathcal{U}\} = \mathcal{U}$。
3. $\mu_X^{-1}(\widehat{A})$は$\mathfrak{U}$と$\widehat{A} \in \mathfrak{U}$のセット、つまり$\beta \beta X$の$\widehat{\widehat{A}}$のセットです。したがって、$\mu_X(\beta \mu_X(\mathfrak{W}))$ と $\mu_X(\mu_{\beta X}(\mathfrak{W}))$ は両方とも $\{A : \widehat{\widehat{A}} \in \mathfrak{W}\}$ です。

$(\beta f)^{-1}(\widehat{B}) = \widehat{f^{-1}(B)}$からも同様に自然性が続きます。これが限外フィルターモナドです。

## マネスの定理

[[top-compact-space|compact]] [[hausdorff-space|Hausdorff space]] $X$ では、各限外フィルター $\mathcal{U}$ は収束し (@thm:fil-compact-ultrafilters)、制限は最大 1 つ (@thm:fil-closure-filters) です。制限値には $\lim \mathcal{U}$ と書き込みます。

::: theorem thm:mnd-manes (たてがみ)
$X$ をコンパクトなハウスドルフ空間とします。この場合、$(X, \lim)$ はウルトラフィルター モナドの代数であり、コンパクト ハウスドルフ空間間の各連続写像は代数の射です。逆に、各代数 $(X, a)$ は、このように $X$ 上のまさに 1 つのコンパクトなハウスドルフ トポロジーから得られ、代数の各射は連続的です。したがって、限外フィルター モナドのアイレンバーグ ムーア圏は $\mathsf{CHaus}$ と同型です。
:::

::: proof
最初の 2 つのステートメントを証明し、@exr:mnd-manes はその逆を証明します。 $a = \lim$にしましょう。 $x$ の主限外フィルターには $x$ の各近傍が含まれるため、$x$ および $a \circ \eta_X = 1$ に収束します。

$\mathfrak{U}$ を $\beta X$ の限外フィルターとし、$y = a(\beta a(\mathfrak{U}))$ とします。 $V$ を $y \in V$ との開集合とする。 $\beta a(\mathfrak{U})$ は $y$ に収束するため、集合 $a^{-1}(V) = \{\mathcal{F} : \lim \mathcal{F} \in V\}$ は $\mathfrak{U}$ にあります。 $\lim \mathcal{F} \in V$ の場合は、$V$ が開いているため、$V \in \mathcal{F}$ になります。つまり、$a^{-1}(V) \subseteq \widehat{V}$、および$\widehat{V} \in \mathfrak{U}$です。これは$V \in \mu_X(\mathfrak{U})$と書いてあります。したがって、$\mu_X(\mathfrak{U})$ は、極限の一意性によって $y$ および $a(\mu_X(\mathfrak{U})) = y$ に収束します。これが結合法則です。

$f \colon X \to Y$ を連続とする。 $\mathcal{U}$ が $x$ に収束すると、$f(\mathcal{U})$ は $f(x)$ (@thm:fil-closure-filters) に収束します。したがって、$f(\lim \mathcal{U}) = \lim \beta f(\mathcal{U})$ は、$f$ が代数の射であることを示しています。
:::

::: lean thm:mnd-manes
:::

3 つの例が続きます。

1. 有限の離散空間はコンパクトハウスドルフです。ここで、$\beta X = X$ と構造マップは $\eta_X$ の逆です。
2. $[0, 1]$ では、各 $n$ のセット $[0, 1/n)$ を含むウルトラフィルターが $0$ に進みます。シーケンスがその限界を見つけるのと同じように、構造マップは限界を選び出します。
3. 自由代数 $(\beta X, \mu_X)$ は、開集合の基礎として集合 $\widehat{A}$ を使用して、離散空間 $X$ をストーンチェク圧縮したものです。有限の $X$ の場合、それは $X$ です。

忘却関手 $\mathsf{CHaus} \to \mathsf{Set}$ は、$\mathsf{Top}$ とそれに続く $U$ への包含です。どちらも左随伴 (@prop:aft-stone-cech、@prop:adj-discrete-indiscrete) を持っているため、左随伴 (@prop:adj-compose) があります。そのモナドはウルトラフィルター モナド (@exr:mnd-chaus) であるため、マネスの定理によれば関手はモナドです。したがって、コンパクトなハウスドルフ空間は、無限アリティの 1 つの操作、つまり限外フィルターの限界を含む集合であり、2 つの法則に従います。

::: check chk:mnd-ultrafilter
1. $X = \{a, b\}$ および $A = \{a\}$ の場合、$\widehat{A} \subseteq \beta X$ とは何ですか?
2. $\eta_{\mathbb{N}}$ のイメージに有限補数を持つすべてのセットを含むウルトラフィルターが $\mathbb{N}$ にないのはなぜですか?
3. 空間 $(0, 1]$ はハウスドルフです。制限のない限外フィルターを見つけてください。
:::
