---
title: 名前とその値
---

$M$ の人は、セット $\{0, 1\}$ またはフィルター $G$ 自体をペアのリストで記述したいと考えています。このセクションではその方法を示し、すべての名前の値を 1 つのセット $M[G]$ に収集します。

## 名前

::: definition def:fnam-name (名前)
$\mathbb{P}$ を強制法ポーズセットとします。 $\mathbb{P}$ 名は、ランクの再帰によって定義されます。 $\tau$ の各要素が順序ペア $(\sigma, p)$ であり、$\sigma$ が $\mathbb{P}$-name および $p \in \mathbb{P}$ である場合、セット $\tau$ は $\mathbb{P}$-*name*、または **強制法的な名前** です。名前の *ドメイン* は $\operatorname{dom}(\tau) = \{\sigma : (\sigma, p) \in \tau \text{ for some } p \in \mathbb{P}\}$ です。

$M$ が $\mathbb{P} \in M$ を含む ZFC の推移モデルである場合、$M^{\mathbb{P}}$ は、$M$ の要素であるすべての $\mathbb{P}$ 名のセットになります。
:::

再帰が許可されます。$(\sigma, p) \in \tau$ の場合、$\sigma$ のランクは $\tau$ よりも小さくなります。名前には、同じ $\sigma$ に対していくつかの条件 $p$ を備えたペア $(\sigma, p)$ を含めることができます。定義では $\mathbb{P}$ の順序は使用しません。特に、$(\sigma, p)$ では $(\sigma, q)$ が $\tau$ の中でより強い条件 $q \le p$ であることは求めません。

*名前とは誰が決めるのですか?* 名前の場合は $1$、他のすべてのセットの場合は $0$ である関数は、「$\sigma$ は $\tau$ のペアの最初の部分である」という関係に沿った再帰によって定義されます。この関係に沿ってランクが下がり、定義内のすべての概念は絶対的になります。したがって、@thm:absm-recursion による「$\tau$ は $\mathbb{P}$ 名です」は、$M$ にとって絶対です。 $M$ の中の人と我々は同意し、$M^{\mathbb{P}} = \{\tau \in M : \tau \text{ is a } \mathbb{P}\text{-name}\}$ です。 $M$ の場合、これはセットではなくクラスです。

名前の *レベル* は、再帰に必要なステップ数を示します。空の名前のレベルは $0$ で、$\operatorname{level}(\tau)$ は各 $\sigma \in \operatorname{dom}(\tau)$ の $\operatorname{level}(\sigma)$ より大きい最小順序数です。 5.1項の8つの名称は$\{\mathbb{1}, a, b\}$以上$1$以下のレベルの名称です。レベルはせいぜいセット$\tau$のランクです。ランクにはペアと条件もカウントされるため、多くの場合、ランクは小さくなります。

@fig:fnam-name-tree は、レベル $2$ の名前を示します。

::: figure fig:fnam-name-tree {fig=f9-fnam-name-tree width=0.8}
$\sigma = \{(\emptyset, a)\}$ および $\nu = \{(\emptyset, \mathbb{1})\}$ をツリーとして含む $\rho = \{(\sigma, \mathbb{1}), (\emptyset, a), (\nu, b)\}$ という名前。各エッジは、そのドメイン内の名前から名前へと進み、条件がエッジに存在します。
:::

## 価値観

::: definition def:fnam-value (値と汎用拡張子)
$M$ を $\mathbb{P} \in M$ による ZFC の推移モデルとし、$G \subseteq \mathbb{P}$ とします。 $\mathbb{P}$ 名 $\tau$ の *値* は再帰によって定義されます。
$$ \tau_G = \{\sigma_G : (\sigma, p) \in \tau \text{ for some } p \in G\} . $$ {#eq:fnam-value}
$G$ が $M$ 上の $\mathbb{P}$ の汎用フィルターである場合、セット $M[G] = \{\tau_G : \tau \in M^{\mathbb{P}}\}$ は、$G$ による $M$ の **汎用拡張** です。
:::

::: example ex:fnam-level-two (誰も区別できない二つの名前)
@fig:fnam-name-tree の $\rho$ という名前を取ります。フィルター $G_a = \{\mathbb{1}, a\}$ の場合、$\mathbb{1}$ と $a$ を含むエントリがカウントされ、$\sigma_{G_a} = \{\emptyset\} = 1$ がカウントされます。つまり$\rho_{G_a} = \{1, 0\} = 2$。 $G_b = \{\mathbb{1}, b\}$ の場合、$\mathbb{1}$ および $b$ のエントリがカウントされます。現在は $\sigma_{G_b} = \emptyset = 0$ と $\nu_{G_b} = 1$ なので、$\rho_{G_b} = \{0, 1\} = 2$ になります。 @fig:fnam-evaluation の左側の部分と右側の部分は 2 つの計算を示しています。

名前 $\{(\emptyset, \mathbb{1}), (\nu, \mathbb{1})\}$ には、両方のフィルターの値 $\{0, 1\} = 2$ も含まれます。したがって、各汎用フィルターに対して同じ値を持つ異なる名前になります。
:::

::: figure fig:fnam-evaluation {fig=f9-fnam-evaluation width=0.95}
2 つのフィルターの名前は @fig:fnam-name-tree です。フィルターにない状態のエッジはカットされます。ノードの値は、残っているエッジの端の値のセットです。
:::

## モデルのセットの名前

各フィルターの値 $2$ を持つ名前はどれですか? $\mathbb{1}$ はすべてのフィルターに含まれるため、最大の条件 $\mathbb{1}$ を持つペアのみを取得します。セットの場合は $x$ しましょう
$$ \check{x} = \{(\check{y}, \mathbb{1}) : y \in x\} . $$
これもまた、$\in$ に沿った再帰です。名前 $\check{x}$ は、$x$ の **正規名** です。表記は「$x$チェック」と読みます。たとえば、$\check{0} = \emptyset$ や $\check{1} = \{(\emptyset, \mathbb{1})\}$ などです。

フィルターにも名前があります。 $\dot{G} = \{(\check{p}, p) : p \in \mathbb{P}\}$ にしましょう。 $p$ のエントリには、「$p$ がフィルター内にある場合、$p$ は要素です」と記載されています。

::: lemma lem:fnam-check (古いセットとフィルターの名前)
$\mathbb{P} \in M$ とし、$G \subseteq \mathbb{P}$ を $\mathbb{1} \in G$ とします。

1. それぞれの $x \in M$ には、$\check{x} \in M^{\mathbb{P}}$ と $\check{x}_G = x$ があります。
2. $\dot{G} \in M^{\mathbb{P}}$と$\dot{G}_G = G$。
:::

::: proof
*パート 1.* 関数 $x \mapsto \check{x}$ は、パラメーター $\mathbb{1}$ を使用した絶対概念からの再帰によって定義されます。したがって、@thm:absm-recursion は絶対であり、$x \in M$ の場合は $\check{x} \in M$ です。値は $\in$ に沿った帰納法によって求められます。すべての $y \in x$ が $\check{y}_G = y$ であるとします。 $\mathbb{1} \in G$ 以降、$\check{x}$ のすべてのエントリがカウントされ、$\check{x}_G = \{\check{y}_G : y \in x\} = x$ になります。

*パート 2.* $\dot{G}$ は、関数 $p \mapsto (\check{p}, p)$ を $M$ に置き換えることにより、$M$ になります。その値は $\{\check{p}_G : p \in G\} = \{p : p \in G\} = G$ です。
:::

ここでは最大の条件が機能します。すべてのフィルターに条件がなければ、常にカウントされる単純なエントリは存在しません。

新しいセットのペアにも名前が必要です。名前 $\sigma$ と $\tau$ については、
$$ \operatorname{up}(\sigma, \tau) = \{(\sigma, \mathbb{1}), (\tau, \mathbb{1})\} , \qquad \operatorname{op}(\sigma, \tau) = \operatorname{up}(\operatorname{up}(\sigma, \sigma), \operatorname{up}(\sigma, \tau)) . $$ {#eq:fnam-pairs}
$\mathbb{1} \in G$の場合は$\operatorname{up}(\sigma, \tau)_G = \{\sigma_G, \tau_G\}$。したがって、$\operatorname{op}(\sigma, \tau)_G = \{\{\sigma_G\}, \{\sigma_G, \tau_G\}\}$、これは順序ペア $(\sigma_G, \tau_G)$ です。

::: example ex:fnam-cohen-name (新しいリアルの名前)
$\mathbb{P} = \operatorname{Fn}(\omega, 2)$ にしましょう。汎用フィルター $G$ は、関数 $g = \bigcup G$ を $\omega$ から $2$ に与えますが、集合 $c = \{n \in \omega : g(n) = 1\}$ は $M$ (@prop:fpos-generic-function) にはありません。値 $c$ を持つ名前はどれですか?条件 $\{(n, 1)\}$ が $G$ にあるとき、数値 $n$ は $c$ にあります。それで名前は
$$ \dot{c} = \{(\check{n}, \{(n, 1)\}) : n \in \omega\} . $$
関数の名前は $\dot{g} = \{(\operatorname{op}(\check{n}, \check{i}), \{(n, i)\}) : n \in \omega,\ i < 2\}$ です。

どちらの名前も $M$ にありますが、値は含まれていません。 $M$ のユーザーには、$\dot{c}$ のすべてのエントリ ($n$ ごとに 1 つ) が表示されます。欠けているのは、エントリが重要であるという知識です。
:::

テキスト内で値が $c$ という名前を持つ名前については、$\dot{c}$ のように文字にドットを書きます。それは習慣であり、操作ではありません。

## 一般的な拡張子

::: theorem thm:fnam-extension (一般的な拡張子)
$M$ を ZFC の可算推移モデルとし、$\mathbb{P} \in M$ を強制法ポーズセットとし、$G$ を $M$ 上の $\mathbb{P}$ 上のジェネリックとする。

1. $M \subseteq M[G]$と$G \in M[G]$。
2. $M[G]$ は可算かつ推移的です。
3. $M[G]$ と $M$ は同じ順序数を持ちます。
4. $N$ が $M \subseteq N$ および $G \in N$ を含む ZF の推移モデルの場合、$M[G] \subseteq N$ になります。
:::

@fig:fnam-extension に結果が表示されます。延長部分は$M$より幅が広く、高くはありません。

::: figure fig:fnam-extension {fig=f9-fnam-extension width=0.62}
汎用拡張 $M[G]$ 内のモデル $M$。新しいセットは色付きの部分にあります。どちらのモデルも順序数が同じであるため、高さも同じになります。各条件に 2 つの互換性のない拡張子がある場合、フィルター $G$ は新しいものです。
:::

::: proof
*その1* @lem:fnam-checkです。

*パート 2.* マップ $\tau \mapsto \tau_G$ は可算セット $M^{\mathbb{P}}$ を $M[G]$ に送信するため、$M[G]$ は可算になります。 $y \in x \in M[G]$ と $x = \tau_G$ を $\tau \in M^{\mathbb{P}}$ にしましょう。 @eq:fnam-value によって、一部の $\sigma \in \operatorname{dom}(\tau)$ には $y = \sigma_G$ があります。 $M$は推移的であり、$\tau \in M$であるため、$\sigma \in M$も同様です。ということで$y \in M[G]$。

*その 3.* まず、各名前の $\operatorname{rank}(\tau_G) \le \operatorname{rank}(\tau)$ です。これは帰納法です。$\tau_G$ の各要素は、$\sigma_G$、$\sigma \in \operatorname{dom}(\tau)$、および $\operatorname{rank}(\sigma_G) \le \operatorname{rank}(\sigma) < \operatorname{rank}(\tau)$ です。ここで、$\alpha \in M[G]$ を順序数、$\alpha = \tau_G$ と $\tau \in M^{\mathbb{P}}$ とします。続いて$\alpha = \operatorname{rank}(\alpha) \le \operatorname{rank}(\tau)$。順位は@prop:absm-recursive-notionsで絶対なので$\operatorname{rank}(\tau) \in M$。 $M$ は推移的であるため、$\alpha \in M$ になります。もう一方の方向はパート 1 です。

*パート 4.* 関数 $\tau \mapsto \tau_G$ は、パラメーター $G$ を使用した絶対概念からの再帰によって定義されます。セット $N$ は、$G \in N$ を使用した ZF の推移モデルです。したがって、@thm:absm-recursion によって、$N$ は名前の値を正しく計算します。 $\tau \in M^{\mathbb{P}}$ の場合は $\tau \in M \subseteq N$ があるため、$\tau_G \in N$ になります。
:::

したがって、$M[G]$ は、$M$ と $G$ を含むモデルの最小候補です。この証明では、$G$ が密集合を満たすことは使用されません。必要なのは $\mathbb{1} \in G$ だけであり、定理は $M[G]$ の公理についてはまだ何も述べていません。一般性はセクション 5.5 に入ります。

::: pitfall
名前 $\tau$ は $M$ にあり、値 $\tau_G$ は $M[G]$ にあります。 $M$の人は$\tau$は知っていますが、$\tau_G$は知りません。したがって、「セット $\dot{c}$ は無限である」は、名前についての正しい文です。これは、無限に多くのエントリがあるためです。この文では値については何も述べられていません。名前 $\{(\check{n}, a) : n \in \omega\}$ は無限で、$G_b$ の値は空です。
:::

::: check chk:fnam-names
1. $\check{0}$、$\check{1}$、$\check{2}$ を使用して、名前 $\check{3}$ を書きます。そのレベルはどのくらいですか?
2. $\mathbb{P} = \{\mathbb{1}, a, b\}$ にしましょう。 $\dot{G}$ のエントリをリストし、定義から $G_a$ の $\dot{G}$ の値を見つけます。
3. $\dot{c}$ を補数の $\omega \setminus c$ の名前に変更します。
4. @thm:fnam-extension の証明は、$M$ が推移的であることをどこで示していますか?
:::
