---
title: 強引な議論が証明するもの
---

$M[G]$ に常に $\aleph_2$ 実数のセットが含まれるようなポセットが見つかったとします。証明は「$M$ を ZFC の可算推移モデルとする」から始まります。しかし、ZFC が一貫している場合 (@prop:absm-no-model)、ZFC はそのようなモデルが存在することを証明しません。何を証明しましたか？

## モデルから一貫性まで

考えられる矛盾を見てください。 ZFC と CH の否定が矛盾する場合は、$\bot$ の証明があります。これは有限のテキストであり、有限の数の公理 (たとえば 20 個) のみを使用します。したがって、これら 20 の公理と $\neg$CH が真となる拡張 $M[G]$ が必要です。 @thm:fnam-zfc のパート 2 は、$M$ に十分な有限リスト $\Lambda$ を提供します。また、有限リストにはモデルがあります。

::: theorem thm:fnam-consistency (強制と一貫性)
$\psi$ を集合論の文とする。 ZFC が証明するような ZFC の公理の有限リスト $\Lambda_0$ があるとします。

> $\Lambda_0$ の可算推移モデル $M$ ごとに、$\psi$ が $M[G]$ で真となるように、$M$ 上の $\mathbb{P}$ に強制法ポーズセット $\mathbb{P} \in M$ と汎用フィルター $G$ があります。

ZFC が一貫している場合、公理 $\psi$ を持つ ZFC は一貫しています。

ZFC が「$\mathbb{1} \Vdash^* \psi$ を伴う強制法ポーズセット $\mathbb{P}$ がある」という文を証明した場合、仮説は真です。
:::

::: proof
ZFC と $\psi$ から矛盾の証明があったとします。この証明では、$\Delta$ を ZFC の公理の有限リストとします。 @thm:fnam-zfc のパート 2 では、$\Delta$ に対する有限リスト $\Lambda_1$ が提供されます。 $\Lambda$ を $\Lambda_1$ と合わせて $\Lambda_0$ とします。

今、私たちはZFCで議論しています。 @thm:absm-ctm により、$\Lambda$ の可算推移モデル $M$ が存在します。仮説によれば、$M[G]$ において $\psi$ が真となるような $\mathbb{P}$ と $G$ が存在します。 $\Lambda_1$ を選択すると、$\Delta$ のすべての文が $M[G]$ で true になります。したがって、$\Delta$ と $\psi$ が true である空ではないセットが存在します。論理規則は、セット内で真である文から、そのセット内で真である文へと導きます。与えられた証明を段階的にたどると、$\bot$ は $M[G]$ で真になります。これは不合理です。したがって、ZFC は矛盾を証明します。

最後の主張については、文を証明する公理と、$\psi$ の強制法定理の証明で $M$ で使用される公理を $\Lambda_0$ に含めます。 $M$ が $\Lambda_0$ の可算推移モデルである場合、$M$ で $\mathbb{1} \Vdash^* \psi$ が真となるような $\mathbb{P} \in M$ が存在します。一般的なフィルター $G$ を考えてみましょう。 @lem:fnam-star-truth により、$M[G]$ では $\psi$ が真になります。
:::

証明は何を使いますか?それは、ある理論の矛盾の証明を、別の理論の矛盾の証明に変えます。各ステップは、有限のテキストに対する有限の操作です。したがって、定理は有限の証明に関する記述であり、有限オブジェクトの弱い理論でそれを証明できます。 ZFC のモデルは必要ありません。セクション 1.7 で述べているように、この章の「ZFC の可算推移モデル」という言葉は短い言い方です。

基本理論は ZFC よりも大きくなる可能性があります。 $\chi$ を文、たとえば大きな枢機卿についての文とします。 $\chi$ を備えた ZFC が仮説を証明する場合、$\chi$ を備えた ZFC の公理の有限リストのモデルに対して、ZFC と $\chi$ の整合性により、ZFC と $\psi$ の整合性が得られます。証明も同じです。

## どのステートメントが変わらないのか

$M$ と $M[G]$ は推移的であり、$M \subseteq M[G]$ です。第 1 章では、何が変えられないのかを説明します。表では、$x$ と $\alpha$ は $M$ にあります。

|ステートメント | $M$ から $M[G]$ | $M[G]$から$M$へ |
|---|---|---|
| $x$ に関する $\Delta_0$ ステートメント |はい |はい |
| $\alpha$ は順序数です。はい |はい |
| $x$ は可算です |はい |いいえ |
| $\alpha$ は枢機卿です |いいえ |はい |
| CH | no | no |

*可算。* $M$ の $x$ と $\omega$ の間の全単射は、$M[G]$ にもまだ存在します。ただし、$M[G]$ は新しいものを使用できます。 $\mathbb{P} = \operatorname{Fn}(\omega, \omega_1^M)$にしましょう。 @prop:fpos-generic-function により、汎用フィルターは $\omega$ から $\omega_1^M$ へのマップを提供します。したがって、$M$ が $\omega_1$ を呼び出す順序数は、$M[G]$ では可算であり、そこでは基数ではなくなります。

*枢機卿。* $M$ のマップで $\alpha$ が枢機卿ではないことが示されている場合、同じマップが $M[G]$ にあります。したがって、$M[G]$ には最大でも $M$ の基数が含まれます。

*CH.* どちらの答えも「いいえ」は第 6 章から来ています。セクション 6.4 は拡張で CH を false にし、セクション 6.6 はそれを true にします。

::: pitfall
「$M[G]$ は $M$ と同じ順序数を持っています」は、同じ基数を持っているとは言いません。強制法引数では、$\aleph_1$ および $2^{\aleph_0}$ をモデルで読み取る必要があります。疑問がある場合は、$\omega_1^M$ または $\omega_1^{M[G]}$ と書き込みます。
:::

## ブール値

強制法言語のステートメント $\varphi$ は、ある条件によっては強制法できますが、他の条件によっては強制法できません。それらはすべて一緒になって 1 つのオブジェクトになります。

::: definition def:fnam-boolean-value (ブール値)
$M$ で計算された $\mathbb{B} = \operatorname{RO}(\mathbb{P})$ とします。 $M^{\mathbb{P}}$ の名前を持つ強制法言語のステートメント $\varphi$ の **ブール値** は次のとおりです。
$$ \lVert \varphi \rVert = \{p \in \mathbb{P} : p \Vdash \varphi\} . $$
:::

@cor:fnam-rules により、セット $U = \lVert \varphi \rVert$ がオープンになり、$U$ が $p$ より下に密集している場合は、$p \in U$ になります。したがって、$U = \neg \neg U$、および $\lVert \varphi \rVert$ は通常の開集合であり、$\mathbb{B}$ の要素です。 @thm:fpos-completion から補完へのマップ $e: \mathbb{P} \to \mathbb{B}$ を呼び出します。こちらは$\neg U = \{q : q \perp u \text{ for all } u \in U\}$。

::: proposition prop:fnam-boolean-rules (ブール値の規則)
$\varphi$ と $\psi$ を強制法言語のステートメントとします。

1. $p \Vdash \varphi$ の場合に限り、$e(p) \le \lVert \varphi \rVert$。
2. $\lVert \neg \varphi \rVert = \neg \lVert \varphi \rVert$、$\lVert \varphi \wedge \psi \rVert = \lVert \varphi \rVert \wedge \lVert \psi \rVert$、$\lVert \varphi \vee \psi \rVert = \lVert \varphi \rVert \vee \lVert \psi \rVert$。
3. $\lVert \forall x\, \varphi(x) \rVert = \bigwedge_\tau \lVert \varphi(\tau) \rVert$ および $\lVert \exists x\, \varphi(x) \rVert = \bigvee_\tau \lVert \varphi(\tau) \rVert$。$\tau$ は $M^{\mathbb{P}}$ 上で実行されます。
4. $G$ が $M$ ではなく $\mathbb{P}$ で汎用である場合、$G \cap \lVert \varphi \rVert \ne \emptyset$ の場合に限り、$\varphi$ は $M[G]$ で true になります。
:::

::: proof
*その 1.* セット $\lVert \varphi \rVert$ は通常オープンです。したがって、$\mathord{\downarrow} p$ が含まれる場合に限り、$e(p) = \neg \neg \mathord{\downarrow} p$ が含まれます。これは、$p \Vdash \varphi$ を意味します。

*パート 2 および 3。* $\lVert \varphi \rVert$ に $q \le p$ がない場合に限り、@cor:fnam-rules、$p \Vdash \neg \varphi$ によって。 $\lVert \varphi \rVert$ はオープンであるため、これは、$p$ がそのすべてのメンバーと互換性がないことを示します。 $\mathbb{B}$ では交差点が交差するため、$\wedge$ と $\forall$ のルールは @lem:fnam-forces-rules のルールとなります。通常のオープンセットのファミリーの結合は、和集合の $\neg \neg$ であり、和集合が $p$ より下に密になるような $p$ のセットです。これは、$\vee$ および $\exists$ のルールです。セット $\lVert \varphi(\tau) \rVert$ は、$\mathbb{B}$ の要素であるため、$M$ でセットを形成します。

*その4* @thm:fnam-truthです。
:::

$\mathbb{P} = \{\mathbb{1}, a, b\}$ の場合、代数 $\mathbb{B}$ には $\emptyset$、$\{a\}$、$\{b\}$、$\mathbb{P}$ の 4 つの要素があります。 $\tau = \{(\emptyset, a)\}$ という名前には、$\lVert \tau = \check{0} \rVert = \{b\}$ と $\lVert \tau = \check{1} \rVert = \{a\}$ があります。 2 つの方程式の結合は $\mathbb{P}$ ですが、$a$ と $b$ 以外には、2 つの方程式のどちらが成立するかを決定する条件はありません。

したがって、「$\varphi$ は $p$ によって強制法される」は代数における不等式であり、各ステートメントは $\mathbb{B}$ の真理値を持ちます。 $0$ と $1$ の間の値は、$\mathbb{1}$ が決定しないステートメントに属します。

## 宇宙を強制法的に支配する

本にはよく「$G$ を $\mathbf{V}$ よりも汎用的にしましょう」と書かれています。 $\mathbb{P}$ の各条件に 2 つの互換性のない拡張がある場合、そのようなフィルターは存在しません。セット $\mathbb{P} \setminus G$ は密です (@prop:fpos-not-in-model の証明)。ただし、$\Vdash^*$ の関係とブール値は $\mathbf{V}$ で意味を成します。彼らは名前と状態についてのみ話します。

::: proposition prop:fnam-universe (宇宙を強制的に支配する)
ZFC の各公理 $\sigma$ について、ZFC は以下を証明します: すべての強制法ポーズセット $\mathbb{P}$ について $\mathbb{1} \Vdash^* \sigma$。 $\varphi$ の後にロジックで $\mathbb{1} \Vdash^* \varphi$ と $\psi$ が続く場合は、$\mathbb{1} \Vdash^* \psi$ になります。
:::

::: proof
あるポーズセットに対して $\mathbb{1} \Vdash^* \sigma$ が false であるとします。 @lem:fnam-star-rules のパート 3 には、$p$ と $p \Vdash^* \neg \sigma$ という条件があります。したがって、「$p \Vdash^* \neg \sigma$ には $\mathbb{P}$ と $p \in \mathbb{P}$ がある」という文は真実です。 @cor:absm-ctm-parameters により、この文は、必要な長さの有限リストの可算推移モデル $M$ に当てはまります。このような $\mathbb{P}, p \in M$ と、$p \in G$ を備えた汎用フィルター $G$ を考えてみましょう。次に、@thm:fnam-zfc のパート 2 に対して、$\sigma$ は $M[G]$ では false になります。 2 番目の主張にも同じ証明があります。そうでない場合、モデル $M[G]$ は $\varphi$ および $\neg \psi$ を満たします。
:::

したがって、「$G$ を $\mathbf{V}$ よりも汎用にし、$\mathbf{V}[G]$ で動作させる」は、$\Vdash^*$ に関する証明として読み取ることができます。証明の各文は、$\mathbb{1}$ またはテキストが $G$ に持つ条件によって強制法されます。セクション 12.4 では、この読み方に属するブール値を使用して名前のモデルを構築します。このボリュームでは、フィルターが保持できるセットであるため、数えられるモデルを取り上げます。

::: check chk:fnam-metatheory
1. 学生はこう言います。「強制法すると、ZFC が CH を証明するのではなく、ZFC の可算推移モデルが存在するという仮定の下でのみ証明されることがわかります。」あなたは何と答えますか？
2. 「$x$ は有限である」というステートメントは、$M$ と $M[G]$ で同じですか?そして、「$x$ は $\omega$ のすべてのサブセットのセットです」?
3. $\operatorname{Fn}(\omega, 2)$ の場合、セット $\lVert \check{0} \in \dot{c} \rVert$ とその補数を $\mathbb{B}$ に記述します。
4. $\mathbb{1}$ が $\varphi$ も $\neg \varphi$ も強制法しないとします。 $\lVert \varphi \rVert$ について何を知っていますか?
:::
