---
title: 注意事項
---

## 歴史

マクレーンは、サブグループと商グループを交換する二重性を探しました。 1950 年に、彼はこの章の公理 [@maclane1950] の初期形式であるアーベル二圏を定義しました。ブフスバウムは 1955 年に正確な圏を定義し、その公理は今日のアーベル圏 [@buchsbaum1955] に近いものでした。

グロタンディークは、1957 年 [@grothendieck1957] の東北論文でアーベル圏という名前を付けました。彼は、@exr:abc-grothendieck の無限和に関する公理 AB3 から AB5 を列挙しました。彼は、AB5 と生成器を備えた圏には十分な単射対象があり、空間上のアーベル群の層が導出関手を持つことを証明しました。

完全な埋め込み定理は、1964 年にミッチェル [@mitchell1964] の論文とフレイド [@freyd1964] の本に登場しました。それはモジュール理論の要素追跡をあらゆる小さなアーベル圏の証明に変えました。

## どこへ行くのか

第 12 章は、空間上のアーベル群の層がアーベル圏を形成し、そのコーカーネルがプレシーブのコーカーネルではないことを証明します。ボリューム A6 は、@sec:abc-embedding の最後のリンク セクションで説明されているように、モジュールの 5 つの補題とスネーク補題を証明し、テンソル積、射影モジュール、および単射モジュールを構築します。ボリューム A10 では、これらの基礎に基づいて派生関手とコホモロジーを構築します。

パッケージ `abelian` は、A4 のスミス正規形を使用して、@alg:abc-kernel によって整数行列のカーネルとコーカーネルを検索します。 @alg:abc-exact によって一連の有限アーベル群の正確性をチェックし、@alg:abc-snake によってスネーク補題の接続マップを構築します。そのテストでは、ランダム図上の 5 つの補題とスネーク補題の 6 項シーケンスをチェックします。

## マスリブ

Mathlib [@mathlib2026] では、ゼロ オブジェクトは `Limits.HasZeroObject`、ゼロ射は `Limits.HasZeroMorphisms`、前加法カテゴリは `Preadditive` です。 @prop:abc-mono-kernelは`Preadditive.mono_iff_cancel_zero`です。双積は `Limits.biprod` で、クラスは `HasBinaryBiproducts` および `HasFiniteBiproducts` で、加法関手は `Functor.Additive` です。カーネルとコーカーネルは `Limits.kernel` と `Limits.cokernel` です。

クラス `Abelian` は、有限積、カーネル、およびコーカーネルを使用して `Preadditive` を拡張し、各単型性がカーネルであり、各準同型がコーカーネルであることを要求します。コイメージとイメージは `Abelian.coimage` と `Abelian.image` で、@thm:abc-coimage-image は `Abelian.coimageIsoImage` になります。カテゴリ `ModuleCat R` とアーベル圏への関手 カテゴリはアーベル インスタンスです。

左完全関手は `Limits.PreservesFiniteLimits` を持つ関手であり、右完全関手は `Limits.PreservesFiniteColimits` を持つ関手です。正確なシーケンスは `ShortComplex.Exact` および `ShortComplex.ShortExact` です。 4 つの補題は `Abelian.mono_of_epi_of_mono_of_mono` と `Abelian.epi_of_epi_of_epi_of_mono` にあり、@thm:abc-five は `Abelian.isIso_of_epi_of_isIso_of_isIso_of_mono` です。ヘビの補題は `ShortComplex.SnakeInput` で、マップは `SnakeInput.δ` です。 @thm:abc-freyd-mitchell の埋め込みは `CategoryTheory.Abelian.freyd_mitchell` で、埋め込み関手は `Abelian.FreydMitchell.functor` です。

## その他の書籍

[@maclane1998, Chapter VIII] は加法圏とアーベル圏を扱い、図の補題を証明します。 [@freyd1964] は、公理からアーベル圏を展開し、埋め込み定理を証明します。
