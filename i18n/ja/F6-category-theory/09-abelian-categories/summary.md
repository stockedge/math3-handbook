---
title: 概要
---

- ゼロ オブジェクトは初期および終端であり、任意の 2 つのオブジェクト間でゼロ射 $X \to 0 \to Y$ (@def:abc-zero) を与えます。尖ったセット、グループ、およびモジュールにはオブジェクトがありませんが、セットにはオブジェクトがありません。
- 前加法範疇には、双一次構成 (@def:abc-preadditive) を持つ射のアーベル群があります。双積 $A \oplus B$ は 5 つの方程式を満たし、積および共積 (@thm:abc-biproduct) です。
- 加法カテゴリは、ゼロ オブジェクトと副積 (@def:abc-additive) を含む前加法です。双積間の射は行列であり、合成は行列の乗算 (@prop:abc-matrices) です。
- カーネル $\ker f$ は $f k = 0$ を持つ普遍射 $k$ であり、コーカーネル $\operatorname{coker} f$ は双対 (@def:abc-kernel) です。前加算カテゴリでは、$f g = 0$ が $g = 0$ (@prop:abc-mono-kernel) を暗黙的に示す場合、$f$ はモノラルになります。
- アーベル カテゴリは加法的で、カーネルとコーカーネルがあり、各モノはカーネル、各エピはコーカーネルです (@def:abc-abelian)。カーネルとコーカーネルを含む加法圏は、各マップ $\bar f \colon \operatorname{coim} f \to \operatorname{im} f$ が同型 (@thm:abc-coimage-image) である場合に正確にアーベルです。
- アーベル圏への加群、有限アーベル群、関手圏はアーベル (@prop:abc-functor-category) です。有限ランクの自由アーベル群は、カーネルお​​よびコーカーネルと加算されますが、アーベル群ではありません (@prop:abc-free-not-abelian)。
- 加法関手は、それぞれの短い完全シーケンスを左が完全なシーケンスに送信する場合は左完全であり、結果が右が完全である場合は右完全です (@def:abc-exact-functor)。関手 $\operatorname{Hom}(A, -)$ は左厳密 (@thm:abc-hom-left-exact) です。右随伴は左完全、左随は右完全 (@prop:abc-adjoint-exact)。
- 5 つの補題 (@thm:abc-five) とスネークの補題 (@thm:abc-snake) の後に、モジュール内の要素を使用した図の追跡が続きます。スネーク補題は、接続マップ $\delta \colon \ker c \to \operatorname{coker} a$ と 6 項の正確な配列を与えます。
- Freyd-Mitchell の定理は、完全で忠実かつ正確な関手 (@thm:abc-freyd-mitchell) によって、加群の圏にそれぞれの小さなアーベル圏を埋め込みます。したがって、要素追跡は、すべてのアーベル圏における図の補題を証明します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $A \oplus B$ |前加法範疇の 2 つのオブジェクトの副積 | @sec:abc-additive |
| $\ker f$ |射 $f$ のカーネル、汎用射 $k$ と $f k = 0$ | |
| $\operatorname{coker} f$ |射 $f$ のコーカーネル、普遍射 $c$ と $c f = 0$ | |
| $\operatorname{coim} f$ |射 $f$ の共像、そのカーネルの共カーネル | |
| $\operatorname{im} f$ |射 $f$ の画像、そのコーカーネルのカーネル | |
